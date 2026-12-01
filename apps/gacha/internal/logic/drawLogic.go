package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type DrawLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDrawLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DrawLogic {
	return &DrawLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *DrawLogic) Draw(in *gacha.DrawRequest) (*gacha.OrderResponse, error) {
	// todo: add your logic here and delete this line

	return &gacha.OrderResponse{}, nil
}
