package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	infinitepb "lucky/apps/gacha/infinite"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishPoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishPoolLogic {
	return &PublishPoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PublishPoolLogic) PublishPool(req *types.InfinitePoolReq) (*types.InfinitePoolItem, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().PublishPool(l.ctx, &infinitepb.PoolKeyRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	item := toPool(resp.Pool)
	return &item, nil
}
