package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CaptureHoldLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCaptureHoldLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CaptureHoldLogic {
	return &CaptureHoldLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CaptureHoldLogic) CaptureHold(in *assets.CaptureHoldRequest) (*assets.CaptureHoldResponse, error) {
	if err := l.svcCtx.Store.CaptureHold(l.ctx, in.RequestId, in.PaymentId); err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.CaptureHoldResponse{Captured: true}, nil
}
