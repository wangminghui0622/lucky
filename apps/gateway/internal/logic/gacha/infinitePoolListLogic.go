package gacha

import (
	"context"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfinitePoolListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfinitePoolListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfinitePoolListLogic {
	return &InfinitePoolListLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InfinitePoolListLogic) InfinitePoolList(req *types.PageReq) (*types.InfinitePoolListResp, error) {
	page, size := normalizePage(req.Page, req.PageSize, 20)
	resp, err := l.svcCtx.GachaRpc.Infinite().ListPools(l.ctx, &infinitepb.ListPoolsRequest{
		PageSize: int32(size), PageToken: pageToken(page, size),
	})
	if err != nil {
		return nil, err
	}
	out := &types.InfinitePoolListResp{NextPageToken: resp.NextPageToken}
	for _, pool := range resp.Pools {
		out.List = append(out.List, toInfinitePoolItem(pool))
	}
	return out, nil
}
