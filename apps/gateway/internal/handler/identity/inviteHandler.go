package identity

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	identitylogic "lucky/apps/gateway/internal/logic/identity"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
)

func InviteInfoHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := identitylogic.NewInviteLogic(r.Context(), svcCtx)
		resp, err := l.Info()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		// 邀请信息本身包含 code 字段（邀请码），小程序请求层会把它误判为
		// 统一响应信封的 code。这里显式套一层统一信封，避免前端把邀请码
		// 当成业务错误码。
		httpx.OkJsonCtx(r.Context(), w, map[string]any{"code": 0, "msg": "", "data": resp})
	}
}

func BindInviteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.BindInviteCodeReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := identitylogic.NewInviteLogic(r.Context(), svcCtx)
		resp, err := l.Bind(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func InviteRecordsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := identitylogic.NewInviteLogic(r.Context(), svcCtx)
		resp, err := l.Records()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
