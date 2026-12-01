package middleware

import (
	"crypto/ed25519"
	"encoding/base64"
	"fmt"
	"net/http"
	"strings"

	"lucky/apps/admin-gateway/internal/consoleauth"
	"lucky/pkg/utils/tenantctx"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/rest/httpx"
)

// ConsoleAuthMiddleware 支持两种凭据：
//  1. X-Admin-Token / Bearer <AdminToken>：共享令牌（开发/内部脚本）；
//  2. Authorization: Bearer <EdDSA JWT>：ops-rpc 签发的控制台会话。
type ConsoleAuthMiddleware struct {
	adminToken string
	publicKey  ed25519.PublicKey
	issuer     string
	audience   string
}

func NewConsoleAuthMiddleware(adminToken, publicKeyBase64, issuer, audience string) *ConsoleAuthMiddleware {
	var pub ed25519.PublicKey
	if raw, err := base64.StdEncoding.DecodeString(publicKeyBase64); err == nil && len(raw) == ed25519.PublicKeySize {
		pub = ed25519.PublicKey(raw)
	}
	return &ConsoleAuthMiddleware{adminToken: adminToken, publicKey: pub, issuer: issuer, audience: audience}
}

func (m *ConsoleAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		claims, err := m.authenticate(r)
		if err != nil {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]any{
				"code": http.StatusUnauthorized, "message": err.Error(), "reason": "CONSOLE_TOKEN_INVALID",
			})
			return
		}
		ctx := consoleauth.WithClaims(r.Context(), claims)
		ctx = tenantctx.WithTenant(ctx, int64(claims.TenantID))
		next(w, r.WithContext(ctx))
	}
}

func (m *ConsoleAuthMiddleware) authenticate(r *http.Request) (*consoleauth.Claims, error) {
	raw := strings.TrimSpace(r.Header.Get("X-Admin-Token"))
	if raw == "" {
		auth := r.Header.Get("Authorization")
		if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
			raw = strings.TrimSpace(auth[len("Bearer "):])
		}
	}
	if raw == "" {
		return nil, fmt.Errorf("缺少控制台令牌")
	}
	if raw == m.adminToken {
		return &consoleauth.Claims{ActorID: 1, TenantID: 1, Name: "admin", Roles: []string{"super_admin"}, SessionID: "admin-token"}, nil
	}
	if m.publicKey == nil {
		return nil, fmt.Errorf("控制台令牌无效")
	}
	parsed, err := jwt.Parse(raw, func(t *jwt.Token) (any, error) {
		if t.Method != jwt.SigningMethodEdDSA {
			return nil, fmt.Errorf("签名算法不受支持")
		}
		return m.publicKey, nil
	}, jwt.WithValidMethods([]string{"EdDSA"}))
	if err != nil || !parsed.Valid {
		return nil, fmt.Errorf("令牌无效或已过期")
	}
	mapClaims, ok := parsed.Claims.(jwt.MapClaims)
	if !ok {
		return nil, fmt.Errorf("令牌声明格式非法")
	}
	if m.issuer != "" && mapClaims["iss"] != m.issuer {
		return nil, fmt.Errorf("令牌签发方不符")
	}
	if m.audience != "" && mapClaims["aud"] != m.audience {
		return nil, fmt.Errorf("令牌受众不符")
	}
	claims := &consoleauth.Claims{
		ActorID:   uint64FromClaims(mapClaims["actor_id"]),
		TenantID:  uint64FromClaims(mapClaims["tenant_id"]),
		Name:      stringFromClaims(mapClaims["name"]),
		Roles:     rolesFromClaims(mapClaims["roles"]),
		SessionID: stringFromClaims(mapClaims["jti"]),
	}
	if claims.ActorID == 0 || claims.TenantID == 0 || claims.SessionID == "" {
		return nil, fmt.Errorf("令牌声明缺少主体信息")
	}
	return claims, nil
}

func uint64FromClaims(v any) uint64 {
	switch t := v.(type) {
	case float64:
		return uint64(t)
	case int64:
		return uint64(t)
	case string:
		var out uint64
		_, _ = fmt.Sscanf(t, "%d", &out)
		return out
	}
	return 0
}

func stringFromClaims(v any) string {
	s, _ := v.(string)
	return s
}

func rolesFromClaims(v any) []string {
	list, ok := v.([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(list))
	for _, item := range list {
		if s, ok := item.(string); ok {
			out = append(out, s)
		}
	}
	return out
}
