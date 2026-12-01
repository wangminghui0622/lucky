package core

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

var (
	ErrInvalidCredentials  = errors.New("invalid credentials")
	ErrInvalidRefreshToken = errors.New("invalid refresh token")
)

type ConsoleAccount struct {
	ID           uint64
	TenantID     uint64
	Username     string
	DisplayName  string
	PasswordHash string
	RoleCodes    []string
	Disabled     bool
	TotpSecret   string
}

type ConsoleSession struct {
	Jti                 string
	FamilyID            string
	AccountID           uint64
	TenantID            uint64
	DisplayName         string
	RoleCodes           []string
	RefreshHash         string
	PreviousRefreshHash string
	FingerprintHash     string
	ExpiresAt           time.Time
	RevokedAt           *time.Time
	Compromised         bool
}

type ConsoleAccountStore interface {
	FindByUsername(ctx context.Context, tenantID uint64, username string) (*ConsoleAccount, error)
	FindByID(ctx context.Context, tenantID, accountID uint64) (*ConsoleAccount, error)
	EnableTotp(ctx context.Context, tenantID, accountID uint64, secret string) error
	ResetTotp(ctx context.Context, tenantID, accountID uint64) error
}

type ConsoleSessionStore interface {
	Create(ctx context.Context, s *ConsoleSession) error
	FindByRefreshHash(ctx context.Context, hash string) (session *ConsoleSession, matchedViaPrevious bool, err error)
	Rotate(ctx context.Context, jti, oldHash, newHash string, newExpiresAt time.Time) error
	Revoke(ctx context.Context, jti string, compromised bool) error
	RevokeActiveByAccount(ctx context.Context, tenantID, accountID uint64) ([]string, error)
}

type SessionRevocationPublisher interface {
	MarkRevoked(ctx context.Context, sessionID string, ttl time.Duration) error
}

type TokenPair struct {
	AccessToken      string
	RefreshToken     string
	SessionID        string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

type SessionManager struct {
	accounts    ConsoleAccountStore
	sessions    ConsoleSessionStore
	hasher      Argon2idHasher
	privateKey  ed25519.PrivateKey
	issuer      string
	audience    string
	accessTTL   time.Duration
	refreshTTL  time.Duration
	revocations SessionRevocationPublisher
	now         func() time.Time
}

func NewSessionManager(accounts ConsoleAccountStore, sessions ConsoleSessionStore, hasher Argon2idHasher,
	privateKey ed25519.PrivateKey, issuer, audience string, accessTTL, refreshTTL time.Duration) (*SessionManager, error) {
	if accounts == nil || sessions == nil || len(privateKey) != ed25519.PrivateKeySize || issuer == "" || audience == "" ||
		accessTTL <= 0 || refreshTTL <= accessTTL {
		return nil, errors.New("invalid session manager config")
	}
	return &SessionManager{
		accounts: accounts, sessions: sessions, hasher: hasher, privateKey: privateKey,
		issuer: issuer, audience: audience, accessTTL: accessTTL, refreshTTL: refreshTTL, now: time.Now,
	}, nil
}

func (m *SessionManager) WithRevocationPublisher(p SessionRevocationPublisher) *SessionManager {
	m.revocations = p
	return m
}

func (m *SessionManager) VerifyPassword(hash, password string) bool {
	return m.hasher.Verify(hash, password)
}

func (m *SessionManager) CreateSessionForAccount(ctx context.Context, account *ConsoleAccount, fingerprint string) (*TokenPair, error) {
	if account == nil || fingerprint == "" || account.Disabled {
		return nil, ErrInvalidCredentials
	}
	now := m.now()
	sessionID, err := RandomToken(24)
	if err != nil {
		return nil, err
	}
	refresh, err := RandomToken(32)
	if err != nil {
		return nil, err
	}
	session := &ConsoleSession{
		Jti: sessionID, FamilyID: sessionID, AccountID: account.ID, TenantID: account.TenantID,
		DisplayName: account.DisplayName, RoleCodes: append([]string(nil), account.RoleCodes...),
		RefreshHash: hashHex(refresh), FingerprintHash: hashHex(fingerprint), ExpiresAt: now.Add(m.refreshTTL),
	}
	if err = m.sessions.Create(ctx, session); err != nil {
		return nil, err
	}
	return m.issue(session, refresh, now)
}

func (m *SessionManager) Refresh(ctx context.Context, refresh, fingerprint string) (*TokenPair, error) {
	if refresh == "" || fingerprint == "" {
		return nil, ErrInvalidRefreshToken
	}
	session, matchedViaPrevious, err := m.sessions.FindByRefreshHash(ctx, hashHex(refresh))
	if err != nil {
		return nil, ErrInvalidRefreshToken
	}
	now := m.now()
	if matchedViaPrevious || session.RevokedAt != nil || session.Compromised ||
		!now.Before(session.ExpiresAt) || session.FingerprintHash != hashHex(fingerprint) {
		m.revoke(ctx, session.FamilyID, true, session.ExpiresAt.Sub(now))
		return nil, ErrInvalidRefreshToken
	}
	next, err := RandomToken(32)
	if err != nil {
		return nil, err
	}
	newExpiresAt := now.Add(m.refreshTTL)
	if err = m.sessions.Rotate(ctx, session.Jti, session.RefreshHash, hashHex(next), newExpiresAt); err != nil {
		m.revoke(ctx, session.FamilyID, true, session.ExpiresAt.Sub(now))
		return nil, ErrInvalidRefreshToken
	}
	session.RefreshHash = hashHex(next)
	session.ExpiresAt = newExpiresAt
	account, err := m.accounts.FindByID(ctx, session.TenantID, session.AccountID)
	if err != nil || account.Disabled {
		m.revoke(ctx, session.FamilyID, true, session.ExpiresAt.Sub(now))
		return nil, ErrInvalidRefreshToken
	}
	session.DisplayName = account.DisplayName
	session.RoleCodes = account.RoleCodes
	return m.issue(session, next, now)
}

func (m *SessionManager) RevokeAccountSessions(ctx context.Context, tenantID, accountID uint64) (uint32, error) {
	if tenantID == 0 || accountID == 0 {
		return 0, errors.New("tenant and account are required")
	}
	ids, err := m.sessions.RevokeActiveByAccount(ctx, tenantID, accountID)
	if err != nil {
		return 0, err
	}
	for _, id := range ids {
		if m.revocations != nil {
			_ = m.revocations.MarkRevoked(ctx, id, m.refreshTTL)
		}
	}
	return uint32(len(ids)), nil
}

func (m *SessionManager) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return errors.New("session id is required")
	}
	if m.revocations != nil {
		if err := m.revocations.MarkRevoked(ctx, sessionID, m.refreshTTL); err != nil {
			return err
		}
	}
	return m.sessions.Revoke(ctx, sessionID, false)
}

func (m *SessionManager) revoke(ctx context.Context, sessionID string, compromised bool, ttl time.Duration) {
	_ = m.sessions.Revoke(ctx, sessionID, compromised)
	if m.revocations != nil && ttl > 0 {
		_ = m.revocations.MarkRevoked(ctx, sessionID, ttl)
	}
}

func (m *SessionManager) issue(session *ConsoleSession, refresh string, now time.Time) (*TokenPair, error) {
	accessExpires := now.Add(m.accessTTL)
	claims := jwt.MapClaims{
		"actor_id": session.AccountID, "tenant_id": session.TenantID, "name": session.DisplayName,
		"roles": session.RoleCodes, "iss": m.issuer, "aud": m.audience, "sub": fmt.Sprint(session.AccountID),
		"jti": session.Jti, "iat": now.Unix(), "exp": accessExpires.Unix(),
	}
	access, err := jwt.NewWithClaims(jwt.SigningMethodEdDSA, claims).SignedString(m.privateKey)
	if err != nil {
		return nil, err
	}
	return &TokenPair{
		AccessToken: access, RefreshToken: refresh, SessionID: session.Jti,
		AccessExpiresAt: accessExpires, RefreshExpiresAt: session.ExpiresAt,
	}, nil
}

func hashHex(s string) string {
	sum := sha256.Sum256([]byte(s))
	return fmt.Sprintf("%x", sum)
}

func RandomToken(size int) (string, error) {
	buf := make([]byte, size)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buf), nil
}
