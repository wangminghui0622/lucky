package logic

import (
	"context"
	"errors"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type PublishCouponTemplateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishCouponTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCouponTemplateLogic {
	return &PublishCouponTemplateLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PublishCouponTemplateLogic) PublishCouponTemplate(in *marketing.PublishCouponTemplateRequest) (*marketing.CouponTemplate, error) {
	tpl := in.Template
	if err := validateCouponTemplate(tpl); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	tenant := couponConsoleTenant(l.ctx, tpl.TenantId)
	tpl.TenantId = tenant
	requestID := in.RequestId
	if requestID == "" {
		requestID = uuid.NewString()
	}
	var saved *couponTemplateVersionRow
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var existing couponTemplateVersionRow
		if err := tx.Raw(`SELECT * FROM coupon_template_versions WHERE tenant_id=? AND request_id=?`, tenant, requestID).
			Scan(&existing).Error; err != nil {
			return err
		}
		if existing.ID > 0 {
			saved = &existing
			return nil
		}
		if err := tx.Exec(`INSERT INTO coupon_template_heads (template_id, next_version, tenant_id)
			VALUES (?, 1, ?) ON DUPLICATE KEY UPDATE template_id=template_id`, tpl.TemplateId, tenant).Error; err != nil {
			return err
		}
		var head struct {
			NextVersion int64 `gorm:"column:next_version"`
		}
		if err := tx.Raw(`SELECT next_version FROM coupon_template_heads WHERE template_id=? FOR UPDATE`, tpl.TemplateId).
			Scan(&head).Error; err != nil {
			return err
		}
		row := &couponTemplateVersionRow{
			TemplateID:        int64(tpl.TemplateId),
			Version:           head.NextVersion,
			Name:              tpl.Name,
			Description:       tpl.Description,
			NaturalDay:        boolToInt(tpl.NaturalDay),
			Enabled:           boolToInt(tpl.Enabled),
			Kind:              int32(tpl.Kind),
			AmountMinor:       tpl.AmountMinor,
			PercentBps:        tpl.PercentBps,
			MinGrossMinor:     tpl.MinGrossMinor,
			Currency:          tpl.Currency,
			Funder:            int32(tpl.Funder),
			Scene:             int32(tpl.Scene),
			MinUnitPriceMinor: tpl.MinUnitPriceMinor,
			MaxUnitPriceMinor: tpl.MaxUnitPriceMinor,
			MinItemCount:      int32(tpl.MinItemCount),
			MaxItemCount:      int32(tpl.MaxItemCount),
			TargetBusinessKey: tpl.TargetBusinessKey,
			ValidityDays:      int32(tpl.ValidityDays),
			RequestID:         requestID,
			PublishedAt:       time.Now(),
		}
		if err := tx.Exec(`INSERT INTO coupon_template_versions
			(template_id, version, name, description, natural_day, enabled, kind, amount_minor, percent_bps,
			 min_gross_minor, currency, funder, scene, min_unit_price_minor, max_unit_price_minor,
			 min_item_count, max_item_count, target_business_key, validity_days, request_id, published_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row.TemplateID, row.Version, row.Name, row.Description, row.NaturalDay, row.Enabled, row.Kind,
			row.AmountMinor, row.PercentBps, row.MinGrossMinor, row.Currency, row.Funder, row.Scene,
			row.MinUnitPriceMinor, row.MaxUnitPriceMinor, row.MinItemCount, row.MaxItemCount,
			row.TargetBusinessKey, row.ValidityDays, row.RequestID, row.PublishedAt, tenant).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE coupon_template_heads SET next_version=?, updated_at=NOW()
			WHERE template_id=?`, row.Version+1, row.TemplateID).Error; err != nil {
			return err
		}
		if err := ensurePlayerCouponTemplate(tx, tenant, tpl); err != nil {
			return err
		}
		saved = row
		return nil
	})
	if err != nil {
		if errors.Is(err, gorm.ErrDuplicatedKey) {
			return nil, status.Error(codes.Aborted, "requestId 已存在")
		}
		return nil, err
	}
	return saved.toProto(tenant), nil
}
