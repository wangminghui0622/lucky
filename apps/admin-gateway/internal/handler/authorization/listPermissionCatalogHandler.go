// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package authorization

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/admin-gateway/internal/logic/authorization"
	"lucky/apps/admin-gateway/internal/svc"
)

// 查看权限目录（authorization.role:read）
func ListPermissionCatalogHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := authorization.NewListPermissionCatalogLogic(r.Context(), svcCtx)
		resp, err := l.ListPermissionCatalog()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
