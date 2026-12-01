package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/google/uuid"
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

func (l *PublishPoolLogic) PublishPool(req *types.PoolKeyReq) (*types.PoolDetail, error) {
	resp, err := l.svcCtx.GachaRpc.PublishPool(l.ctx, &gacha.PublishPoolRequest{
		PoolId: req.PoolId, RequestId: uuid.NewString(),
	})
	if err != nil {
		return nil, err
	}
	return toPoolDetail(resp.Pool), nil
}
