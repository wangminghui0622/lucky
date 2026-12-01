package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PoolListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 赏池列表
func NewPoolListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PoolListLogic {
	return &PoolListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PoolListLogic) PoolList(req *types.PageReq) (*types.PoolListResp, error) {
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
	resp, err := l.svcCtx.GachaRpc.ListPools(l.ctx, &gacha.ListPoolsRequest{
		PageSize:  int32(size),
		PageToken: pageToken(page, size),
	})
	if err != nil {
		return nil, err
	}
	out := &types.PoolListResp{}
	for _, pool := range resp.Pools {
		out.List = append(out.List, poolItem(pool))
	}
	return out, nil
}
