package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCouponPoolEntryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCouponPoolEntryLogic {
	return &GetCouponPoolEntryLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetCouponPoolEntry 查看券池记录
func (l *GetCouponPoolEntryLogic) GetCouponPoolEntry(in *marketing.GetCouponPoolEntryRequest) (*marketing.CouponPoolEntry, error) {
	// todo: add your logic here and delete this line

	return &marketing.CouponPoolEntry{}, nil
}
