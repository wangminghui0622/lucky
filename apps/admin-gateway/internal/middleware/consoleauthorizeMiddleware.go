package middleware

import (
	"net/http"

	"lucky/apps/admin-gateway/internal/consoleauth"
)

// ConsoleAuthorizeMiddleware 当前只做认证兜底；细粒度 RBAC 由 ops 授权中心提供。
// goctl 生成的 @server 组有时只挂 ConsoleAuthorize，因此这里在缺少 claims 时
// 委托 ConsoleAuth 完成验签，保证下游 RPC 能拿到 tenant/user 上下文。
type ConsoleAuthorizeMiddleware struct {
	auth *ConsoleAuthMiddleware
}

func NewConsoleAuthorizeMiddleware(auth *ConsoleAuthMiddleware) *ConsoleAuthorizeMiddleware {
	return &ConsoleAuthorizeMiddleware{auth: auth}
}

func (m *ConsoleAuthorizeMiddleware) Handle(next http.HandlerFunc) http.HandlerFunc {
	authenticated := m.auth.Handle(next)
	return func(w http.ResponseWriter, r *http.Request) {
		if consoleauth.ClaimsFrom(r.Context()) != nil {
			next(w, r)
			return
		}
		authenticated(w, r)
	}
}
