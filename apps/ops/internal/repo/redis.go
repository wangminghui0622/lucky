package repo

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"lucky/apps/ops/internal/core"

	"github.com/redis/go-redis/v9"
)

const (
	// loginTicketTTL 登录票据有效期。
	loginTicketTTL = 5 * time.Minute
	// loginTicketPrefix 登录票据 Redis 键前缀。
	loginTicketPrefix = "console:login_ticket:"
	// revokedSessionPrefix 已吊销会话 Redis 键前缀。
	revokedSessionPrefix = "console:session:revoked:"
)

type LoginTicketPayload struct {
	TenantID          uint64 `json:"tenant_id"`
	AccountID         uint64 `json:"account_id"`
	Username          string `json:"username"`
	PendingTotpSecret string `json:"pending_totp_secret,omitempty"`
}

type LoginTicketStore struct {
	rdb *redis.Client
}

func NewLoginTicketStore(rdb *redis.Client) *LoginTicketStore {
	return &LoginTicketStore{rdb: rdb}
}

func (s *LoginTicketStore) Save(ctx context.Context, ticket string, payload LoginTicketPayload) error {
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return s.rdb.Set(ctx, loginTicketPrefix+ticket, data, loginTicketTTL).Err()
}

func (s *LoginTicketStore) Get(ctx context.Context, ticket string) (*LoginTicketPayload, error) {
	data, err := s.rdb.Get(ctx, loginTicketPrefix+ticket).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var payload LoginTicketPayload
	if err = json.Unmarshal(data, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func (s *LoginTicketStore) Delete(ctx context.Context, ticket string) error {
	return s.rdb.Del(ctx, loginTicketPrefix+ticket).Err()
}

type RevocationPublisher struct {
	rdb *redis.Client
}

func NewRevocationPublisher(rdb *redis.Client) *RevocationPublisher {
	return &RevocationPublisher{rdb: rdb}
}

func (p *RevocationPublisher) MarkRevoked(ctx context.Context, sessionID string, ttl time.Duration) error {
	return p.rdb.Set(ctx, revokedSessionPrefix+sessionID, "1", ttl).Err()
}

// IsRevoked 供网关需要时查询；当前最小实现由 admin-gateway 本地验签后不查 Redis。
func IsRevoked(ctx context.Context, rdb *redis.Client, sessionID string) (bool, error) {
	err := rdb.Get(ctx, revokedSessionPrefix+sessionID).Err()
	if errors.Is(err, redis.Nil) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	return true, nil
}

var _ core.ConsoleAccountStore = (*AccountStore)(nil)
var _ core.ConsoleSessionStore = (*SessionStore)(nil)
var _ core.SessionRevocationPublisher = (*RevocationPublisher)(nil)
