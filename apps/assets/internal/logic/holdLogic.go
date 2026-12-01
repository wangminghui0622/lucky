package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type HoldLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewHoldLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HoldLogic {
	return &HoldLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *HoldLogic) Hold(in *assets.HoldRequest) (*assets.HoldResponse, error) {
	// todo: add your logic here and delete this line

	return &assets.HoldResponse{}, nil
}
