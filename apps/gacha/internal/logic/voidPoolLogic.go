package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type VoidPoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVoidPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VoidPoolLogic {
	return &VoidPoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *VoidPoolLogic) VoidPool(in *gacha.VoidPoolRequest) (*gacha.PoolResponse, error) {
	pool, err := l.svcCtx.Store.VoidPool(l.ctx, in.PoolId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.PoolResponse{Pool: toPool(pool)}, nil
}
