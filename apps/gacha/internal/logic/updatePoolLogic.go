package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdatePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePoolLogic {
	return &UpdatePoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdatePoolLogic) UpdatePool(in *gacha.UpdatePoolRequest) (*gacha.PoolResponse, error) {
	// todo: add your logic here and delete this line

	return &gacha.PoolResponse{}, nil
}
