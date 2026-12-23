package identity

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"errors"
	"strings"
	"time"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

	"github.com/golang-jwt/jwt/v4"
	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	sessionTokenTypeAccess  = "access"
	sessionTokenTypeRefresh = "refresh"
)

type sessionClaims struct {
	UserId          int64  `json:"uid"`
	TenantId        int64  `json:"tid"`
	Username        string `json:"username"`
	TokenType       string `json:"typ,omitempty"`
	SessionId       string `json:"sid,omitempty"`
	FingerprintHash string `json:"fph,omitempty"`
	jwt.RegisteredClaims
}

func accessTokenTTL(svcCtx *svc.ServiceContext) time.Duration {
	seconds := svcCtx.Config.JwtExpireSeconds
	if seconds <= 0 {
		seconds = 86400
	}
	return time.Duration(seconds) * time.Second
}

func refreshTokenTTL(svcCtx *svc.ServiceContext) time.Duration {
	seconds := svcCtx.Config.RefreshTokenExpireSeconds
	if seconds <= 0 {
		seconds = 2592000
	}
	return time.Duration(seconds) * time.Second
}

func sessionFingerprintHash(fingerprint string) string {
	value := strings.TrimSpace(fingerprint)
	if value == "" {
		return ""
	}
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}

func parseSessionToken(secret, raw string) (*sessionClaims, error) {
	var claims sessionClaims
	parsed, err := jwt.ParseWithClaims(strings.TrimSpace(raw), &claims, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, errors.New("unexpected signing method")
		}
		return []byte(secret), nil
	})
	if err != nil || !parsed.Valid {
		return nil, errors.New("invalid token")
	}
	return &claims, nil
}

func signSessionToken(secret string, claims sessionClaims) (string, error) {
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString([]byte(secret))
}

func issueRefreshToken(svcCtx *svc.ServiceContext, tenantID, userID int64, username, fingerprint, sessionID string) (token string, expiresAt int64, sid string, err error) {
	now := time.Now()
	sid = strings.TrimSpace(sessionID)
	if sid == "" {
		sid = uuid.NewString()
	}
	expires := now.Add(refreshTokenTTL(svcCtx))
	claims := sessionClaims{
		UserId: userID, TenantId: tenantID, Username: username,
		TokenType: sessionTokenTypeRefresh, SessionId: sid,
		FingerprintHash: sessionFingerprintHash(fingerprint),
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}
	token, err = signSessionToken(svcCtx.Config.JwtSecret, claims)
	if err != nil {
		return "", 0, "", err
	}
	return token, expires.Unix(), sid, nil
}

func issueAccessToken(svcCtx *svc.ServiceContext, tenantID, userID int64, username, sessionID string) (token string, expiresAt int64, err error) {
	now := time.Now()
	expires := now.Add(accessTokenTTL(svcCtx))
	claims := sessionClaims{
		UserId: userID, TenantId: tenantID, Username: username,
		TokenType: sessionTokenTypeAccess, SessionId: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	}
	token, err = signSessionToken(svcCtx.Config.JwtSecret, claims)
	if err != nil {
		return "", 0, err
	}
	return token, expires.Unix(), nil
}

// enrichLoginResp keeps the access token issued by identity-rpc and adds the
// refresh/session fields expected by the server_v2 mini-app auth contract.
func enrichLoginResp(svcCtx *svc.ServiceContext, resp *identity.LoginResp, fingerprint string) (*types.LoginResp, error) {
	if resp == nil || strings.TrimSpace(resp.Token) == "" || resp.UserId <= 0 {
		return nil, status.Error(codes.Internal, "identity login returned empty token")
	}
	claims, err := parseSessionToken(svcCtx.Config.JwtSecret, resp.Token)
	if err != nil || claims.UserId != resp.UserId || claims.TenantId <= 0 {
		return nil, status.Error(codes.Internal, "identity login returned invalid token")
	}
	accessExpiresAt := time.Now().Add(accessTokenTTL(svcCtx)).Unix()
	if claims.ExpiresAt != nil && claims.ExpiresAt.Unix() > 0 {
		accessExpiresAt = claims.ExpiresAt.Unix()
	}
	refreshToken, refreshExpiresAt, sessionID, err := issueRefreshToken(
		svcCtx, claims.TenantId, resp.UserId, claims.Username, fingerprint, "",
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "issue refresh token failed")
	}
	return &types.LoginResp{
		UserId:           resp.UserId,
		Token:            resp.Token,
		PublicUserId:     resp.PublicUserId,
		RefreshToken:     refreshToken,
		AccessExpiresAt:  accessExpiresAt,
		RefreshExpiresAt: refreshExpiresAt,
		SessionId:        sessionID,
	}, nil
}

type SessionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SessionLogic {
	return &SessionLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// Refresh implements the server_v2 POST /auth/refresh contract:
// refreshToken + clientFingerprint are required and return a rotated session.
func (l *SessionLogic) Refresh(req *types.RefreshTokenReq) (*types.RefreshTokenResp, error) {
	refreshToken := strings.TrimSpace(req.RefreshToken)
	fingerprint := strings.TrimSpace(req.ClientFingerprint)
	if refreshToken == "" || fingerprint == "" {
		return nil, status.Error(codes.InvalidArgument, "refreshToken and clientFingerprint are required")
	}
	claims, err := parseSessionToken(l.svcCtx.Config.JwtSecret, refreshToken)
	if err != nil || claims.TokenType != sessionTokenTypeRefresh || claims.UserId <= 0 || claims.TenantId <= 0 {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}
	if claims.FingerprintHash != "" {
		expected := sessionFingerprintHash(fingerprint)
		if subtle.ConstantTimeCompare([]byte(claims.FingerprintHash), []byte(expected)) != 1 {
			return nil, status.Error(codes.Unauthenticated, "client fingerprint mismatch")
		}
	}
	profile, err := l.svcCtx.IdentityRpc.GetProfile(l.ctx, &identity.GetProfileReq{UserId: claims.UserId})
	if err != nil || profile == nil || profile.UserId != claims.UserId {
		return nil, status.Error(codes.Unauthenticated, "invalid refresh token")
	}
	username := strings.TrimSpace(claims.Username)
	if username == "" {
		username = profile.Username
	}
	sessionID := strings.TrimSpace(claims.SessionId)
	if sessionID == "" {
		sessionID = uuid.NewString()
	}
	accessToken, accessExpiresAt, err := issueAccessToken(l.svcCtx, claims.TenantId, claims.UserId, username, sessionID)
	if err != nil {
		return nil, status.Error(codes.Internal, "issue access token failed")
	}
	nextRefreshToken, refreshExpiresAt, sid, err := issueRefreshToken(
		l.svcCtx, claims.TenantId, claims.UserId, username, fingerprint, sessionID,
	)
	if err != nil {
		return nil, status.Error(codes.Internal, "issue refresh token failed")
	}
	return &types.RefreshTokenResp{
		Token:            accessToken,
		RefreshToken:     nextRefreshToken,
		AccessExpiresAt:  accessExpiresAt,
		RefreshExpiresAt: refreshExpiresAt,
		SessionId:        sid,
	}, nil
}
