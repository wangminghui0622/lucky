package logic

import (
	"context"
	"strings"
	"time"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/internal/repo"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
)

func defaultTenant(in uint64) uint64 {
	if in == 0 {
		return 1
	}
	return in
}

func toTokens(pair *core.TokenPair) *ops.ConsoleSessionTokens {
	return &ops.ConsoleSessionTokens{
		AccessToken: pair.AccessToken, RefreshToken: pair.RefreshToken, TokenType: "Bearer",
		AccessExpiresAtUnix: pair.AccessExpiresAt.Unix(), RefreshExpiresAtUnix: pair.RefreshExpiresAt.Unix(),
		SessionId: pair.SessionID,
	}
}

// accountRoleCodes 从数据库权威解析账号角色编码（不信任 JWT 快照）。
func accountRoleCodes(ctx context.Context, s *svc.ServiceContext, tenantID, accountID uint64) []string {
	account, err := repo.NewAccountStore(s.DB).FindByID(ctx, tenantID, accountID)
	if err != nil {
		return nil
	}
	return account.RoleCodes
}

func trimNonEmpty(s string) string {
	return strings.TrimSpace(s)
}

var nowTime = time.Now
