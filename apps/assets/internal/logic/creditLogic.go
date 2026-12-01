package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreditLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreditLogic {
	return &CreditLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreditLogic) Credit(in *assets.CreditRequest) (*assets.CreditResponse, error) {
	if err := l.svcCtx.Store.Credit(l.ctx, in.RequestId, in.UserId, int32(in.WalletKind), in.AmountFen, in.BizType, in.BizId); err != nil {
		return nil, mapError(l.ctx, err)
	}
	w, err := l.svcCtx.Store.GetWallet(l.ctx, in.UserId, int32(in.WalletKind))
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.CreditResponse{LedgerNo: "cr:" + in.RequestId, AvailableFen: w.AvailableFen}, nil
}
