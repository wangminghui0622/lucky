package middleware

import (
	"net/http"
	"strings"

	"lucky/pkg/utils/tenantctx"
	"lucky/pkg/utils/userctx"

	"github.com/golang-jwt/jwt/v4"
	"github.com/zeromicro/go-zero/rest/httpx"
)

type jwtClaims struct {
	UserId          int64  `json:"uid"`
	TenantId        int64  `json:"tid"`
	Username        string `json:"username"`
	TokenType       string `json:"typ,omitempty"`
	SessionId       string `json:"sid,omitempty"`
	FingerprintHash string `json:"fph,omitempty"`
	jwt.RegisteredClaims
}

type JwtAuthMiddleware struct {
	secret string
}

func NewJwtAuthMiddleware(secret string) *JwtAuthMiddleware {
	return &JwtAuthMiddleware{secret: secret}
}

func (m *JwtAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("Authorization")
		if !strings.HasPrefix(strings.ToLower(raw), "bearer ") {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		token := strings.TrimSpace(raw[len("Bearer "):])
		var claims jwtClaims
		parsed, err := jwt.ParseWithClaims(token, &claims, func(t *jwt.Token) (any, error) {
			if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, jwt.ErrSignatureInvalid
			}
			return []byte(m.secret), nil
		})
		if err != nil || !parsed.Valid || claims.UserId <= 0 || claims.TenantId <= 0 ||
			(claims.TokenType != "" && claims.TokenType != "access") {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		ctx := tenantctx.WithTenant(r.Context(), claims.TenantId)
		ctx = userctx.WithUserID(ctx, claims.UserId)
		next(w, r.WithContext(ctx))
	}
}
