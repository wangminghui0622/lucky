package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPoolLogic {
	return &GetPoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 玩家
func (l *GetPoolLogic) GetPool(in *gacha.GetPoolRequest) (*gacha.PoolResponse, error) {
	// todo: add your logic here and delete this line

	return &gacha.PoolResponse{}, nil
}
