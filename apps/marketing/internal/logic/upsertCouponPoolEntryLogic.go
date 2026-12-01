package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsertCouponPoolEntryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertCouponPoolEntryLogic {
	return &UpsertCouponPoolEntryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// UpsertCouponPoolEntry 创建/编辑券池记录（id=0 创建，id>0 编辑）
func (l *UpsertCouponPoolEntryLogic) UpsertCouponPoolEntry(in *marketing.UpsertCouponPoolEntryRequest) (*marketing.CouponPoolEntry, error) {
	// todo: add your logic here and delete this line

	return &marketing.CouponPoolEntry{}, nil
}
