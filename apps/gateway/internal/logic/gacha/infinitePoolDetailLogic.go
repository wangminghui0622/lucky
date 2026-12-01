package gacha

import (
	"context"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfinitePoolDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfinitePoolDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfinitePoolDetailLogic {
	return &InfinitePoolDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InfinitePoolDetailLogic) InfinitePoolDetail(req *types.InfinitePoolDetailReq) (*types.InfinitePoolDetailResp, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().GetPool(l.ctx, &infinitepb.GetPoolRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	return toInfinitePoolDetail(resp.Pool), nil
}
