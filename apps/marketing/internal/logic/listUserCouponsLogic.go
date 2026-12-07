package logic

import (
	"context"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListUserCouponsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListUserCouponsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserCouponsLogic {
	return &ListUserCouponsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func couponTenant(ctx context.Context) (int64, error) {
	tenant, err := tenantctx.FromContext(ctx)
	if err != nil || tenant <= 0 {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return tenant, nil
}

func couponTimestamp(t *time.Time) string {
	if t == nil {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func (l *ListUserCouponsLogic) ListUserCoupons(in *marketing.ListUserCouponsReq) (*marketing.ListUserCouponsResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	var rows []struct {
		ID        int64      `gorm:"column:id"`
		CouponNo  string     `gorm:"column:coupon_no"`
		Template  string     `gorm:"column:template_no"`
		Name      string     `gorm:"column:name"`
		Kind      int64      `gorm:"column:kind"`
		Value     int64      `gorm:"column:value"`
		MinGross  int64      `gorm:"column:min_gross"`
		Status    int64      `gorm:"column:status"`
		ExpiresAt *time.Time `gorm:"column:expires_at"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_coupons AS c").
		Select("c.id, c.coupon_no, c.template_no, t.name, t.kind, t.value, t.min_gross, c.status, c.expires_at").
		Joins("JOIN coupon_templates AS t ON t.tenant_id = c.tenant_id AND t.template_no = c.template_no").
		Where("c.tenant_id = ? AND c.user_id = ?", tenant, in.UserId).
		Order("c.id DESC").
		Limit(200).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	now := time.Now()
	out := &marketing.ListUserCouponsResp{Items: make([]*marketing.CouponItem, 0, len(rows))}
	for _, row := range rows {
		usable := row.Status == userCouponStatusAvailable && (row.ExpiresAt == nil || row.ExpiresAt.After(now))
		out.Items = append(out.Items, &marketing.CouponItem{
			Id: row.ID, CouponNo: row.CouponNo, TemplateNo: row.Template,
			Name: row.Name, Kind: row.Kind, Value: row.Value, MinGross: row.MinGross,
			Status: row.Status, ExpiresAt: couponTimestamp(row.ExpiresAt), Usable: usable,
		})
	}
	return out, nil
}
