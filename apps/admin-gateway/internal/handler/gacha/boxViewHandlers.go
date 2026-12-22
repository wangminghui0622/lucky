package gacha

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/zeromicro/go-zero/rest/httpx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	gachalogic "lucky/apps/admin-gateway/internal/logic/gacha"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
)

var errBadRequest = status.Error(codes.InvalidArgument, "invalid id")

type boxViewReq struct {
	BoxId string `path:"boxId"`
}

func BoxViewHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req boxViewReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		boxID, err := strconv.ParseInt(strings.TrimSpace(req.BoxId), 10, 64)
		if err != nil || boxID <= 0 {
			httpx.ErrorCtx(r.Context(), w, errBadRequest)
			return
		}
		resp, err := gachalogic.NewBoxViewLogic(r.Context(), svcCtx).GetBoxView(boxID)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

type poolVersionReq struct {
	PoolId  string `path:"poolId"`
	Version string `path:"version"`
}

func GetPoolVersionHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req poolVersionReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		poolID, err := strconv.ParseInt(strings.TrimSpace(req.PoolId), 10, 64)
		if err != nil || poolID <= 0 {
			httpx.ErrorCtx(r.Context(), w, errBadRequest)
			return
		}
		resp, err := gachalogic.NewBoxViewLogic(r.Context(), svcCtx).GetPoolVersion(poolID, req.Version)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

type listBoxPoolsReq struct {
	Page     int    `form:"page,optional"`
	PageSize int    `form:"pageSize,optional"`
	Keyword  string `form:"keyword,optional"`
}

func ListBoxPoolsHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req listBoxPoolsReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gachalogic.NewBoxListLogic(r.Context(), svcCtx).ListBoxPools(req.Page, req.PageSize, req.Keyword)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}

func AssignLuckyGashaponHandler(svcCtx *svc.ServiceContext) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var req types.BoxLuckyAssignReq
		if err := httpx.Parse(r, &req); err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		resp, err := gachalogic.NewAssignLuckyGashaponLogic(r.Context(), svcCtx).Assign(&req)
		if err != nil {
			httpx.ErrorCtx(r.Context(), w, err)
			return
		}
		httpx.OkJsonCtx(r.Context(), w, resp)
	}
}
