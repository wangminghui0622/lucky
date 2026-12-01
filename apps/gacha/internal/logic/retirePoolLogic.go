package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RetirePoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRetirePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetirePoolLogic {
	return &RetirePoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RetirePoolLogic) RetirePool(in *gacha.RetirePoolRequest) (*gacha.PoolResponse, error) {
	pool, err := l.svcCtx.Store.RetirePool(l.ctx, in.PoolId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.PoolResponse{Pool: toPool(pool)}, nil
}
