package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishCouponTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishCouponTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCouponTemplateLogic {
	return &PublishCouponTemplateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PublishCouponTemplateLogic) PublishCouponTemplate(req *types.PublishCouponTemplateReq) (*types.CouponTemplate, error) {
	tpl, err := l.svcCtx.MarketingRpc.PublishCouponTemplate(l.ctx, &marketing.PublishCouponTemplateRequest{
		RequestId: req.RequestId,
		Template: &marketing.CouponTemplate{
			TemplateId: req.TemplateId, TenantId: uint64(req.TenantId), Kind: parseCouponKind(req.Kind),
			AmountMinor: req.AmountMinor, MinGrossMinor: req.MinGrossMinor, Currency: req.Currency,
			Funder: parseDiscountFunder(req.Funder), Scene: marketing.CheckoutScene(req.Scene),
			PercentBps: req.PercentBps, MinUnitPriceMinor: req.MinUnitPriceMinor,
			MaxUnitPriceMinor: req.MaxUnitPriceMinor, MinItemCount: req.MinItemCount,
			MaxItemCount: req.MaxItemCount, TargetBusinessKey: req.TargetBusinessKey,
			ValidityDays: req.ValidityDays, Name: req.Name, Description: req.Description,
			NaturalDay: req.NaturalDay, Enabled: req.Enabled,
		},
	})
	if err != nil {
		return nil, err
	}
	out := toCouponTemplate(tpl)
	return &out, nil
}
