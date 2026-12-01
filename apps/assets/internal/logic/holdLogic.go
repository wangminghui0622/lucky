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
	return &HoldLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *HoldLogic) Hold(in *assets.HoldRequest) (*assets.HoldResponse, error) {
	result, err := l.svcCtx.Store.Hold(l.ctx, in.RequestId, in.UserId, int32(in.WalletKind), in.AmountFen, in.BizType, in.BizId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.HoldResponse{
		RequestId: result.RequestID, Status: assets.HoldStatus(result.Status),
		AvailableFen: result.AvailableFen, HeldFen: result.HeldFen,
	}, nil
}
