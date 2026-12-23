package match

import (
	"net/http"

	"github.com/zeromicro/go-zero/rest/httpx"

	matchlogic "lucky/apps/gateway/internal/logic/match"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
)

func ListConfigsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.ListConfigs()
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func GetConfigHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchPoolReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.GetConfig(req.ConfigId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func KingHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchPoolReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.GetConfig(req.ConfigId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp.King)
	}
}

func KingHistoryHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchKingHistoryReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.KingHistory(req.ConfigId, req.Page, req.PageSize)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func QuoteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchQuoteReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.Quote(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func PurchaseHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchPurchaseReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.Purchase(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if resp != nil && resp.RequestId == "" {
			resp.RequestId = req.RequestId
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func PaymentStatusHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchPaymentStatusReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.PaymentStatus(req.RequestId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		if resp != nil && resp.RequestId == "" {
			resp.RequestId = req.RequestId
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func SessionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchSessionReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.GetSession(req.SessionId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func DestinyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SessionId  int64 `path:"sessionId" validate:"gte=1"`
			PatternId  int32 `json:"patternId" validate:"required,gte=1,lte=9"`
			BuffChoice int32 `json:"buffChoice,optional" validate:"omitempty,gte=0,lte=9"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.SelectDestiny(req.SessionId, req.PatternId, req.BuffChoice, false)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func SecondDestinyHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SessionId int64 `path:"sessionId" validate:"gte=1"`
			PatternId int32 `json:"patternId" validate:"required,gte=1,lte=9"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.SelectDestiny(req.SessionId, req.PatternId, 0, true)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func RoundHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchRoundReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.GetRound(req.SessionId, req.RoundNo)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func PairHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			SessionId  int64   `path:"sessionId" validate:"gte=1"`
			RoundNo    int32   `path:"roundNo" validate:"gte=1"`
			Cards      []int32 `json:"cards,optional"`
			FirstCard  int32   `json:"firstCard,optional"`
			SecondCard int32   `json:"secondCard,optional"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.ApplyPair(req.SessionId, req.RoundNo, &types.MatchPairReq{
			Cards: req.Cards, FirstCard: req.FirstCard, SecondCard: req.SecondCard,
		})
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func DestinyDrawHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchRoundReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.ApplyDestinyDraw(req.SessionId, req.RoundNo)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func CompleteHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchRoundReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.CompleteRound(req.SessionId, req.RoundNo)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func SkipHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchSessionReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.Skip(req.SessionId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func RecordsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchRecordListReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.ListRecords(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func GetAppearanceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req struct {
			ConfigId int64 `form:"configId" validate:"gte=1"`
		}
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.GetAppearance(req.ConfigId)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func SetAppearanceHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.MatchSetAppearanceReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		l := matchlogic.NewMatchLogic(r.Context(), svcCtx)
		resp, err := l.SetAppearance(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
