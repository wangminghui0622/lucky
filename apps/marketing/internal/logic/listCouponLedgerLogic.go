package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponLedgerLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponLedgerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponLedgerLogic {
	return &ListCouponLedgerLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListCouponLedger 券池/用户券变动流水
func (l *ListCouponLedgerLogic) ListCouponLedger(in *marketing.ListCouponLedgerRequest) (*marketing.ListCouponLedgerReply, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListCouponLedgerReply{}, nil
}
