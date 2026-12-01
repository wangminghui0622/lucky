package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	infinitepb "lucky/apps/gacha/infinite"

	"github.com/zeromicro/go-zero/core/logx"
)

type OfflinePoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOfflinePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OfflinePoolLogic {
	return &OfflinePoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *OfflinePoolLogic) OfflinePool(req *types.InfinitePoolReq) (*types.InfinitePoolItem, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().OfflinePool(l.ctx, &infinitepb.PoolKeyRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	item := toPool(resp.Pool)
	return &item, nil
}
