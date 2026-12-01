package infinite

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	infinitepb "lucky/apps/gacha/infinite"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePoolLogic {
	return &CreatePoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreatePoolLogic) CreatePool(req *types.CreateInfinitePoolReq) (*types.InfinitePoolItem, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().CreatePool(l.ctx, &infinitepb.CreatePoolRequest{
		RequestId: req.RequestId, Name: req.Name, PriceFen: req.PriceFen, ConfigJson: req.ConfigJson,
		Groups: toGroups(req.Groups), Prizes: toPrizes(req.Prizes),
	})
	if err != nil {
		return nil, err
	}
	item := toPool(resp.Pool)
	return &item, nil
}
