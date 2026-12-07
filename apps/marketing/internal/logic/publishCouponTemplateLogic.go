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
	"gorm.io/gorm/clause"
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
		if err := tx.Table("coupon_template_versions").
			Where("tenant_id = ? AND request_id = ?", tenant, requestID).
			Limit(1).
			Scan(&existing).Error; err != nil {
			return err
		}
		if existing.ID > 0 {
			saved = &existing
			return nil
		}
		if err := tx.Table("coupon_template_heads").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
				"template_id": gorm.Expr("template_id"),
			})}).
			Create(map[string]any{
				"template_id": tpl.TemplateId, "next_version": 1, "tenant_id": tenant,
			}).Error; err != nil {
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
		if err := tx.Table("coupon_template_versions").Create(map[string]any{
			"template_id": row.TemplateID, "version": row.Version, "name": row.Name,
			"description": row.Description, "natural_day": row.NaturalDay, "enabled": row.Enabled,
			"kind": row.Kind, "amount_minor": row.AmountMinor, "percent_bps": row.PercentBps,
			"min_gross_minor": row.MinGrossMinor, "currency": row.Currency, "funder": row.Funder,
			"scene": row.Scene, "min_unit_price_minor": row.MinUnitPriceMinor,
			"max_unit_price_minor": row.MaxUnitPriceMinor, "min_item_count": row.MinItemCount,
			"max_item_count": row.MaxItemCount, "target_business_key": row.TargetBusinessKey,
			"validity_days": row.ValidityDays, "request_id": row.RequestID,
			"published_at": row.PublishedAt, "tenant_id": tenant,
		}).Error; err != nil {
			return err
		}
		if err := tx.Table("coupon_template_heads").
			Where("template_id = ?", row.TemplateID).
			Updates(map[string]any{
				"next_version": row.Version + 1, "updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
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
