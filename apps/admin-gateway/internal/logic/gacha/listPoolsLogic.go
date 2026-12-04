package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"
	"lucky/pkg/utils/pagination"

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
	page, size := pagination.NormalizeInt(req.Page, req.PageSize, 20)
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
