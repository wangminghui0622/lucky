package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCouponTemplateLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetCouponTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCouponTemplateLogic {
	return &GetCouponTemplateLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetCouponTemplateLogic) GetCouponTemplate(req *types.GetCouponTemplateReq) (*types.CouponTemplate, error) {
	tpl, err := l.svcCtx.MarketingRpc.GetCouponTemplate(l.ctx, &marketing.GetCouponTemplateRequest{
		TenantId: uint64(req.TenantId), TemplateId: uint64(req.TemplateId),
	})
	if err != nil {
		return nil, err
	}
	out := toCouponTemplate(tpl)
	return &out, nil
}
