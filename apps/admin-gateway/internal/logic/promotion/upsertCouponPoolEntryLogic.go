package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsertCouponPoolEntryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpsertCouponPoolEntryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertCouponPoolEntryLogic {
	return &UpsertCouponPoolEntryLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpsertCouponPoolEntryLogic) Create(req *types.CreateCouponPoolEntryReq) (*types.CouponPoolEntry, error) {
	entry, err := l.svcCtx.MarketingRpc.UpsertCouponPoolEntry(l.ctx, &marketing.UpsertCouponPoolEntryRequest{
		RequestId: req.RequestId, TenantId: uint64(req.TenantId),
		Entry: &marketing.CouponPoolEntry{
			TemplateId: req.TemplateId, Count: req.Count, DrawCount: req.DrawCount,
			StartAtUnixMillis: req.StartAtUnixMillis, Enabled: req.Enabled,
		},
	})
	if err != nil {
		return nil, err
	}
	out := toCouponPoolEntry(entry)
	return &out, nil
}

func (l *UpsertCouponPoolEntryLogic) Update(req *types.UpdateCouponPoolEntryReq) (*types.CouponPoolEntry, error) {
	entry, err := l.svcCtx.MarketingRpc.UpsertCouponPoolEntry(l.ctx, &marketing.UpsertCouponPoolEntryRequest{
		RequestId: req.RequestId, TenantId: uint64(req.TenantId),
		Entry: &marketing.CouponPoolEntry{
			Id: req.EntryId, TemplateId: req.TemplateId, Count: req.Count, DrawCount: req.DrawCount,
			StartAtUnixMillis: req.StartAtUnixMillis, Enabled: req.Enabled,
		},
	})
	if err != nil {
		return nil, err
	}
	out := toCouponPoolEntry(entry)
	return &out, nil
}
