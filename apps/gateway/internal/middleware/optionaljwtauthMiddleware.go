package middleware

import (
	"net/http"
	"strings"

	"lucky/pkg/utils/tenantctx"
	"lucky/pkg/utils/userctx"

	"github.com/golang-jwt/jwt/v4"
)

// OptionalJwtAuthMiddleware 在 Authorization 存在且合法时注入用户/租户上下文；
// 未登录或令牌非法时继续匿名访问，供公开的赏池列表/详情做可选资格过滤。
type OptionalJwtAuthMiddleware struct {
	secret string
}

func NewOptionalJwtAuthMiddleware(secret string) *OptionalJwtAuthMiddleware {
	return &OptionalJwtAuthMiddleware{secret: secret}
}

func (m *OptionalJwtAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := strings.TrimSpace(r.Header.Get("Authorization"))
		if !strings.HasPrefix(strings.ToLower(raw), "bearer ") {
			next(w, r)
			return
		}
		var claims jwtClaims
		parsed, err := jwt.ParseWithClaims(strings.TrimSpace(raw[len("Bearer "):]), &claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(m.secret), nil
		})
		if err != nil || !parsed.Valid || claims.UserId <= 0 || claims.TenantId <= 0 ||
			(claims.TokenType != "" && claims.TokenType != "access") {
			next(w, r)
			return
		}
		ctx := tenantctx.WithTenant(r.Context(), claims.TenantId)
		ctx = userctx.WithUserID(ctx, claims.UserId)
		next(w, r.WithContext(ctx))
	}
}
