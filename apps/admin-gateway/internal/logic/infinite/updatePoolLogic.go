package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	infinitepb "lucky/apps/gacha/infinite"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdatePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePoolLogic {
	return &UpdatePoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdatePoolLogic) UpdatePool(req *types.UpdateInfinitePoolReq) (*types.InfinitePoolItem, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().UpdatePool(l.ctx, &infinitepb.UpdatePoolRequest{
		PoolId: req.PoolId, RequestId: req.RequestId, Name: req.Name, PriceFen: req.PriceFen,
		ConfigJson: req.ConfigJson, Groups: toGroups(req.Groups), Prizes: toPrizes(req.Prizes),
	})
	if err != nil {
		return nil, err
	}
	item := toPool(resp.Pool)
	return &item, nil
}
