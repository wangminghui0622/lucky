package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListCouponTemplatesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponTemplatesLogic {
	return &ListCouponTemplatesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListCouponTemplatesLogic) ListCouponTemplates(in *marketing.ListCouponTemplatesReq) (*marketing.ListCouponTemplatesResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	var rows []struct {
		ID         int64  `gorm:"column:id"`
		TemplateNo string `gorm:"column:template_no"`
		Name       string `gorm:"column:name"`
		Kind       int64  `gorm:"column:kind"`
		Value      int64  `gorm:"column:value"`
		MinGross   int64  `gorm:"column:min_gross"`
		Status     int64  `gorm:"column:status"`
		Claimed    int64  `gorm:"column:claimed"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT t.id, t.template_no, t.name, t.kind, t.value, t.min_gross, t.status,
		(SELECT COUNT(*) FROM user_coupons c WHERE c.tenant_id=t.tenant_id AND c.user_id=? AND c.template_no=t.template_no) AS claimed
		FROM coupon_templates t
		WHERE t.tenant_id=? AND t.status=?
		ORDER BY t.id DESC LIMIT 100`, in.UserId, tenant, couponTemplateStatusPublished).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &marketing.ListCouponTemplatesResp{Items: make([]*marketing.CouponTemplateItem, 0, len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, &marketing.CouponTemplateItem{
			Id: row.ID, TemplateNo: row.TemplateNo, Name: row.Name,
			Kind: row.Kind, Value: row.Value, MinGross: row.MinGross,
			Status: row.Status, Claimed: row.Claimed > 0,
		})
	}
	return out, nil
}
