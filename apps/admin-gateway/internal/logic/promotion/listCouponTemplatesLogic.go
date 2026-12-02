package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponTemplatesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCouponTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponTemplatesLogic {
	return &ListCouponTemplatesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListCouponTemplatesLogic) ListCouponTemplates(req *types.ListCouponTemplatesReq) (*types.ListCouponTemplatesResp, error) {
	reply, err := l.svcCtx.MarketingRpc.ListCouponTemplateVersions(l.ctx, &marketing.ListCouponTemplateVersionsRequest{
		TenantId: uint64(req.TenantId), AfterTemplateId: uint64(req.AfterTemplateId),
		AfterVersion: uint64(req.AfterVersion), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListCouponTemplatesResp{
		Templates:           make([]types.CouponTemplate, 0, len(reply.Templates)),
		NextAfterTemplateId: reply.NextAfterTemplateId,
		NextAfterVersion:    reply.NextAfterVersion,
	}
	for _, tpl := range reply.Templates {
		out.Templates = append(out.Templates, toCouponTemplate(tpl))
	}
	return out, nil
}
