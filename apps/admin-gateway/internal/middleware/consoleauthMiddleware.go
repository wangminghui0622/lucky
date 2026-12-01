package middleware

import (
	"net/http"
	"strconv"
	"strings"

	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type ConsoleAuthMiddleware struct {
	token string
}

func NewConsoleAuthMiddleware(token string) *ConsoleAuthMiddleware {
	return &ConsoleAuthMiddleware{token: token}
}

func (m *ConsoleAuthMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		raw := r.Header.Get("X-Admin-Token")
		if raw == "" {
			auth := r.Header.Get("Authorization")
			if strings.HasPrefix(strings.ToLower(auth), "bearer ") {
				raw = strings.TrimSpace(auth[len("Bearer "):])
			}
		}
		if raw == "" || raw != m.token {
			httpx.WriteJson(w, http.StatusUnauthorized, map[string]string{"error": "unauthorized"})
			return
		}
		tenantID := int64(1)
		if v := r.Header.Get("X-Tenant-Id"); v != "" {
			id, err := strconv.ParseInt(v, 10, 64)
			if err != nil || id <= 0 {
				httpx.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid tenant id"})
				return
			}
			tenantID = id
		}
		next(w, r.WithContext(tenantctx.WithTenant(r.Context(), tenantID)))
	}
}
