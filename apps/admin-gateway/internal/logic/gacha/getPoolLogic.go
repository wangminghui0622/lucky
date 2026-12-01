package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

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

func (l *GetPoolLogic) GetPool(req *types.PoolKeyReq) (*types.PoolDetail, error) {
	resp, err := l.svcCtx.GachaRpc.GetPool(l.ctx, &gacha.GetPoolRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	return toPoolDetail(resp.Pool), nil
}
