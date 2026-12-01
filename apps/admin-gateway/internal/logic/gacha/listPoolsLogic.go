package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPoolsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoolsLogic {
	return &ListPoolsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListPoolsLogic) ListPools(req *types.ListPoolsReq) (*types.PoolListResp, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.PageSize
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	resp, err := l.svcCtx.GachaRpc.ListAdminPools(l.ctx, &gacha.ListAdminPoolsRequest{
		PageSize: int32(size), PageToken: pageToken(page, size), Status: poolStatusValue(req.Status),
	})
	if err != nil {
		return nil, err
	}
	out := &types.PoolListResp{List: []types.PoolDetail{}}
	for _, pool := range resp.Pools {
		if detail := toPoolDetail(pool); detail != nil {
			out.List = append(out.List, *detail)
		}
	}
	out.Total = int64(len(out.List))
	return out, nil
}
