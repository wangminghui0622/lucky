package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdjustCouponPoolEntryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAdjustCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdjustCouponPoolEntryLogic {
	return &AdjustCouponPoolEntryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// AdjustCouponPoolEntry 管理员增加/减少券池库存（写流水）
func (l *AdjustCouponPoolEntryLogic) AdjustCouponPoolEntry(in *marketing.AdjustCouponPoolEntryRequest) (*marketing.CouponPoolEntry, error) {
	// todo: add your logic here and delete this line

	return &marketing.CouponPoolEntry{}, nil
}
