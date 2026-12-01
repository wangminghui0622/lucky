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
	return &ReleaseHoldLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ReleaseHoldLogic) ReleaseHold(in *assets.ReleaseHoldRequest) (*assets.ReleaseHoldResponse, error) {
	if err := l.svcCtx.Store.ReleaseHold(l.ctx, in.RequestId, in.Reason); err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.ReleaseHoldResponse{Released: true}, nil
}
