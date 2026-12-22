// Package httpcors provides a small CORS middleware shared by the HTTP gateways.
package httpcors

import (
	"net/http"
	"strings"
)

const (
	allowMethods  = "GET, POST, PUT, PATCH, DELETE, OPTIONS, HEAD"
	allowHeaders  = "Authorization, Content-Type, Idempotency-Key, X-Requested-With, X-Request-Id, X-Tenant-Id, X-Admin-Token, Accept, Origin, Cache-Control, Pragma"
	exposeHeaders = "Content-Type, Content-Length, Idempotency-Key, X-Request-Id"
	maxAge        = "86400"
)

// Filter adds CORS response headers and answers preflight requests directly.
// The returned middleware is safe to use for LAN test environments where the
// frontend may be served from a different host or port than the API gateway.
func Filter() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			origin := strings.TrimSpace(r.Header.Get("Origin"))
			header := w.Header()
			if origin != "" {
				header.Set("Access-Control-Allow-Origin", origin)
				header.Set("Access-Control-Allow-Credentials", "true")
				header.Add("Vary", "Origin")
			} else {
				header.Set("Access-Control-Allow-Origin", "*")
			}
			header.Set("Access-Control-Allow-Methods", allowMethods)
			header.Set("Access-Control-Allow-Headers", allowHeaders)
			header.Set("Access-Control-Expose-Headers", exposeHeaders)
			header.Set("Access-Control-Max-Age", maxAge)
			if strings.EqualFold(strings.TrimSpace(r.Header.Get("Access-Control-Request-Private-Network")), "true") {
				header.Set("Access-Control-Allow-Private-Network", "true")
			}
			if r.Method == http.MethodOptions {
				w.WriteHeader(http.StatusNoContent)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// Middleware adapts Filter to go-zero rest.Server.Use signature.
func Middleware(next http.HandlerFunc) http.HandlerFunc {
	return Filter()(next).ServeHTTP
}
