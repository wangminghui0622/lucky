package session

import (
	"net/http"

	"lucky/apps/admin-gateway/internal/logic/session"
	"lucky/apps/admin-gateway/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

func GetConsoleTabsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := session.NewGetConsoleTabsLogic(r.Context(), svcCtx)
		resp, err := l.GetConsoleTabs()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
