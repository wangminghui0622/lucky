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
	// todo: add your logic here and delete this line

	return &gacha.PoolResponse{}, nil
}
