package consoleauth

import "context"

type Claims struct {
	ActorID   uint64
	TenantID  uint64
	Name      string
	Roles     []string
	SessionID string
}

type ctxKey int

// claimsKey 是控制台登录态写入 context 的私有 key。
const claimsKey ctxKey = iota

func WithClaims(ctx context.Context, claims *Claims) context.Context {
	return context.WithValue(ctx, claimsKey, claims)
}

func ClaimsFrom(ctx context.Context) *Claims {
	claims, _ := ctx.Value(claimsKey).(*Claims)
	return claims
}
