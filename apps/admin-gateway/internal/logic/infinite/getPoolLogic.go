package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	infinitepb "lucky/apps/gacha/infinite"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPoolLogic {
	return &GetPoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetPoolLogic) GetPool(req *types.InfinitePoolReq) (*types.InfinitePoolItem, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().GetPool(l.ctx, &infinitepb.GetPoolRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	item := toPool(resp.Pool)
	return &item, nil
}
