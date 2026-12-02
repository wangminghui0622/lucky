package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdjustCouponPoolEntryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdjustCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdjustCouponPoolEntryLogic {
	return &AdjustCouponPoolEntryLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *AdjustCouponPoolEntryLogic) AdjustCouponPoolEntry(req *types.AdjustCouponPoolEntryReq) (*types.CouponPoolEntry, error) {
	entry, err := l.svcCtx.MarketingRpc.AdjustCouponPoolEntry(l.ctx, &marketing.AdjustCouponPoolEntryRequest{
		TenantId: uint64(req.TenantId), EntryId: req.EntryId, Delta: req.Delta, Remark: req.Remark,
		OperatorType: "ADMIN",
	})
	if err != nil {
		return nil, err
	}
	out := toCouponPoolEntry(entry)
	return &out, nil
}
