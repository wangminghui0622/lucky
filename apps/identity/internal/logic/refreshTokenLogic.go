package logic

import (
	"context"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RefreshTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRefreshTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RefreshTokenLogic {
	return &RefreshTokenLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RefreshTokenLogic) RefreshToken(in *identity.RefreshTokenReq) (*identity.LoginResp, error) {
	raw := strings.TrimSpace(in.Token)
	if raw == "" {
		return nil, status.Error(codes.Unauthenticated, "token required")
	}
	c, err := parseToken(l.svcCtx.Config.JwtSecret, raw)
	if err != nil || c.UserId <= 0 || c.TenantId <= 0 {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	user, err := l.svcCtx.Store.GetByID(l.ctx, c.UserId)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	token, err := issueToken(l.svcCtx.Config.JwtSecret, user.TenantID, user.ID, user.Username, l.svcCtx.Config.JwtExpire())
	if err != nil {
		return nil, status.Error(codes.Internal, "issue token failed")
	}
	return &identity.LoginResp{UserId: user.ID, Token: token, PublicUserId: user.PublicID.String}, nil
}
