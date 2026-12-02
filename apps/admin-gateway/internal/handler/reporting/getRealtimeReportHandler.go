package reporting

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"
	"lucky/apps/admin-gateway/internal/logic/reporting"
	"lucky/apps/admin-gateway/internal/svc"
)

func GetRealtimeReportHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := reporting.NewGetRealtimeReportLogic(r.Context(), svcCtx)
		resp, err := l.GetRealtimeReport()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
		} else {
			httpx.OkJsonCtx(r.Context(), w, resp)
		}
	}
}
