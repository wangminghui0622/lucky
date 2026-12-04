package middleware

import (
	"context"
	"net/http"
	"strconv"

	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/rest/httpx"
)

// defaultTenantID 是未显式传租户时使用的默认租户，仅用于单租户开发/演示环境。
const defaultTenantID int64 = 1

type tenantKey struct{}

// TenantMiddleware 从请求头读取租户，未携带时使用默认租户。
// 网关只把租户放进上下文，再通过 gRPC metadata 透传，不直接访问数据库。
func TenantMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tenantID := defaultTenantID
		if raw := r.Header.Get("X-Tenant-Id"); raw != "" {
			id, err := strconv.ParseInt(raw, 10, 64)
			if err != nil || id <= 0 {
				httpx.WriteJson(w, http.StatusBadRequest, map[string]string{"error": "invalid tenant id"})
				return
			}
			tenantID = id
		}
		ctx := context.WithValue(r.Context(), tenantKey{}, tenantID)
		ctx = tenantctx.WithTenant(ctx, tenantID)
		next(w, r.WithContext(ctx))
	}
}

// TenantFromContext 读取 TenantMiddleware 写入的租户 ID。
func TenantFromContext(ctx context.Context) (int64, bool) {
	id, ok := ctx.Value(tenantKey{}).(int64)
	return id, ok && id > 0
}
