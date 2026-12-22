package logic

import (
	"context"
	"strings"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetCouponTemplateByNoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCouponTemplateByNoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCouponTemplateByNoLogic {
	return &GetCouponTemplateByNoLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetCouponTemplateByNoLogic) GetCouponTemplateByNo(in *marketing.GetCouponTemplateByNoReq) (*marketing.CouponTemplateItem, error) {
	tenant := currentTenant(l.ctx)
	templateNo := strings.TrimSpace(in.TemplateNo)
	if templateNo == "" {
		return nil, status.Error(codes.InvalidArgument, "template_no required")
	}
	var row struct {
		ID         int64  `gorm:"column:id"`
		TemplateNo string `gorm:"column:template_no"`
		Name       string `gorm:"column:name"`
		Kind       int64  `gorm:"column:kind"`
		Value      int64  `gorm:"column:value"`
		MinGross   int64  `gorm:"column:min_gross"`
		Status     int64  `gorm:"column:status"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("coupon_templates").
		Select("id, template_no, name, kind, value, min_gross, status").
		Where("tenant_id = ? AND template_no = ? AND status = ?", tenant, templateNo, couponTemplateStatusPublished).
		Limit(1).Scan(&row)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if row.ID <= 0 {
		return nil, status.Error(codes.NotFound, "coupon template not found")
	}
	return &marketing.CouponTemplateItem{
		Id: row.ID, TemplateNo: row.TemplateNo, Name: row.Name, Kind: row.Kind,
		Value: row.Value, MinGross: row.MinGross, Status: row.Status,
	}, nil
}
