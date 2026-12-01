package gacha

import (
	"net/http"

	"lucky/apps/gateway/internal/logic/gacha"
	"lucky/apps/gateway/internal/svc"

	"github.com/zeromicro/go-zero/rest/httpx"
)

type compatGashaponReq struct {
	ConfigId int64 `path:"configId" validate:"gte=1"`
}

type compatBoxReq struct {
	BoxId int64 `path:"boxId" validate:"gte=1"`
}

type compatGashaponBuyReq struct {
	ConfigId  int64  `path:"configId" validate:"gte=1"`
	RequestId string `header:"Idempotency-Key,optional"`
	Count     int32  `json:"count" validate:"gte=1,lte=100"`
}

type compatBoxBuyReq struct {
	RequestId string `header:"Idempotency-Key,optional"`
	BoxId     int64  `json:"boxId" validate:"gte=1"`
}

type compatQuoteReq struct {
	BoxId int64 `form:"boxId" validate:"gte=1"`
}

type compatRecordsReq struct {
	RequestId string `form:"requestId,optional"`
	Page      int32  `form:"page,default=1"`
	PageSize  int32  `form:"pageSize,default=10"`
}

func CompatPlayPoolsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		mode := r.URL.Query().Get("mode")
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).PlayPools(mode)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatGashaponDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compatGashaponReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).GashaponDetail(req.ConfigId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatBoxListHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).BoxList()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatBoxDetailHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compatBoxReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).BoxDetail(req.BoxId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatRecentWinsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		resp := gacha.NewCompatLogic(r.Context(), svcCtx).RecentWins()
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatGashaponBuyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compatGashaponBuyReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).Buy(req.ConfigId, req.Count, req.RequestId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatBoxBuyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compatBoxBuyReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).Buy(req.BoxId, 1, req.RequestId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatQuoteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compatQuoteReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).Quote(req.BoxId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatDrawRecordsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compatRecordsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).DrawRecords(req.RequestId, req.Page, req.PageSize)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompatGashaponRecordsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req compatRecordsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gacha.NewCompatLogic(r.Context(), svcCtx).GashaponRecords(req.RequestId, req.Page, req.PageSize)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
