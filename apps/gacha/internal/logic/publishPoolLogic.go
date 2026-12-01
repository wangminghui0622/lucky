package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishPoolLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishPoolLogic {
	return &PublishPoolLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PublishPoolLogic) PublishPool(in *gacha.PublishPoolRequest) (*gacha.PoolResponse, error) {
	// todo: add your logic here and delete this line

	return &gacha.PoolResponse{}, nil
}
