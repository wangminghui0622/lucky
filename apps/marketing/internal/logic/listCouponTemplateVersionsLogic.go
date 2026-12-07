package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponTemplateVersionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponTemplateVersionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponTemplateVersionsLogic {
	return &ListCouponTemplateVersionsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListCouponTemplateVersionsLogic) ListCouponTemplateVersions(in *marketing.ListCouponTemplateVersionsRequest) (*marketing.ListCouponTemplateVersionsReply, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	var rows []couponTemplateVersionRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_template_versions").
		Where("tenant_id = ? AND ((template_id > ?) OR (template_id = ? AND version > ?))",
			tenant, in.AfterTemplateId, in.AfterTemplateId, in.AfterVersion).
		Order("template_id ASC, version ASC").
		Limit(pageSize + 1).
		Find(&rows).Error; err != nil {
		return nil, err
	}
	out := &marketing.ListCouponTemplateVersionsReply{}
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		out.NextAfterTemplateId = uint64(last.TemplateID)
		out.NextAfterVersion = uint64(last.Version)
	}
	out.Templates = make([]*marketing.CouponTemplate, 0, len(rows))
	for i := range rows {
		out.Templates = append(out.Templates, rows[i].toProto(tenant))
	}
	return out, nil
}
