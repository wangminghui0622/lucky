package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/store"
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
	order, _, err := l.svcCtx.Store.Draw(l.ctx, store.DrawInput{
		RequestID: in.RequestId,
		UserID:    in.UserId,
		PaymentID: in.PaymentId,
	})
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.OrderResponse{Order: toOrder(order)}, nil
}
