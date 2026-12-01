package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReleaseHoldLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReleaseHoldLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReleaseHoldLogic {
	return &ReleaseHoldLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ReleaseHoldLogic) ReleaseHold(in *assets.ReleaseHoldRequest) (*assets.ReleaseHoldResponse, error) {
	// todo: add your logic here and delete this line

	return &assets.ReleaseHoldResponse{}, nil
}
