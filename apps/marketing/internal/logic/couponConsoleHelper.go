package logic

import (
	"context"
	"fmt"
	"regexp"
	"time"

	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var couponCurrencyRe = regexp.MustCompile(`^[A-Z]{3}$`)
var couponBusinessKeyRe = regexp.MustCompile(`^[A-Za-z0-9_.:-]{1,64}$`)

const (
	playerCouponKindFixedMinor  = 1    // 固定金额券
	playerCouponKindPercentBps  = 2    // 折扣券（万分比）
	playerCouponKindFree        = 3    // 免单券
	playerCouponKindCustomMinor = 4    // 自定义金额券
	maxGrantCoupons             = 1000 // 单次发券数量上限
)

type couponTemplateVersionRow struct {
	ID                int64     `gorm:"column:id;primaryKey"`
	TemplateID        int64     `gorm:"column:template_id"`
	Version           int64     `gorm:"column:version"`
	Name              string    `gorm:"column:name"`
	Description       string    `gorm:"column:description"`
	NaturalDay        int32     `gorm:"column:natural_day"`
	Enabled           int32     `gorm:"column:enabled"`
	Kind              int32     `gorm:"column:kind"`
	AmountMinor       int64     `gorm:"column:amount_minor"`
	PercentBps        int32     `gorm:"column:percent_bps"`
	MinGrossMinor     int64     `gorm:"column:min_gross_minor"`
	Currency          string    `gorm:"column:currency"`
	Funder            int32     `gorm:"column:funder"`
	Scene             int32     `gorm:"column:scene"`
	MinUnitPriceMinor int64     `gorm:"column:min_unit_price_minor"`
	MaxUnitPriceMinor int64     `gorm:"column:max_unit_price_minor"`
	MinItemCount      int32     `gorm:"column:min_item_count"`
	MaxItemCount      int32     `gorm:"column:max_item_count"`
	TargetBusinessKey string    `gorm:"column:target_business_key"`
	ValidityDays      int32     `gorm:"column:validity_days"`
	RequestID         string    `gorm:"column:request_id"`
	PublishedAt       time.Time `gorm:"column:published_at"`
}

type couponPoolEntryRow struct {
	ID             int64     `gorm:"column:id"`
	TemplateID     int64     `gorm:"column:template_id"`
	Count          int32     `gorm:"column:count"`
	RemainingCount int32     `gorm:"column:remaining_count"`
	DrawCount      int32     `gorm:"column:draw_count"`
	StartAt        int64     `gorm:"column:start_at"`
	Enabled        int32     `gorm:"column:enabled"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
	TemplateName   string    `gorm:"column:template_name"`
}

type couponLedgerRow struct {
	ID           int64     `gorm:"column:id"`
	EntryID      int64     `gorm:"column:entry_id"`
	UserCouponID int64     `gorm:"column:user_coupon_id"`
	UserID       int64     `gorm:"column:user_id"`
	EventType    string    `gorm:"column:event_type"`
	Delta        int32     `gorm:"column:delta"`
	BeforeCount  int32     `gorm:"column:before_count"`
	AfterCount   int32     `gorm:"column:after_count"`
	BeforeStatus int32     `gorm:"column:before_status"`
	AfterStatus  int32     `gorm:"column:after_status"`
	OperatorType string    `gorm:"column:operator_type"`
	OperatorID   int64     `gorm:"column:operator_id"`
	OrderID      string    `gorm:"column:order_id"`
	Remark       string    `gorm:"column:remark"`
	CreatedAt    time.Time `gorm:"column:created_at"`
}

type userCouponGrantRow struct {
	ID                int64      `gorm:"column:id;primaryKey"`
	TenantID          uint64     `gorm:"column:tenant_id"`
	CouponNo          string     `gorm:"column:coupon_no"`
	UserID            int64      `gorm:"column:user_id"`
	TemplateNo        string     `gorm:"column:template_no"`
	PoolEntryID       int64      `gorm:"column:pool_entry_id"`
	CustomAmountMinor int64      `gorm:"column:custom_amount_minor"`
	Status            int32      `gorm:"column:status"`
	ExpiresAt         *time.Time `gorm:"column:expires_at"`
	CreatedAt         time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt         time.Time  `gorm:"column:updated_at;autoUpdateTime"`
}

func couponConsoleTenant(ctx context.Context, requested uint64) uint64 {
	if requested > 0 {
		return requested
	}
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func toUnixMillis(value time.Time) uint64 {
	if value.IsZero() {
		return 0
	}
	return uint64(value.UnixMilli())
}

func (r *couponTemplateVersionRow) toProto(tenant uint64) *marketing.CouponTemplate {
	status := marketing.CouponTemplateStatus_COUPON_TEMPLATE_STATUS_PUBLISHED
	if r.Enabled == 0 {
		status = marketing.CouponTemplateStatus_COUPON_TEMPLATE_STATUS_DISABLED
	}
	return &marketing.CouponTemplate{
		TemplateId:        uint64(r.TemplateID),
		Version:           uint64(r.Version),
		TenantId:          tenant,
		Status:            status,
		Kind:              marketing.CouponTemplateKind(r.Kind),
		AmountMinor:       r.AmountMinor,
		MinGrossMinor:     r.MinGrossMinor,
		Currency:          r.Currency,
		Funder:            marketing.DiscountFunder(r.Funder),
		Scene:             marketing.CheckoutScene(r.Scene),
		PercentBps:        r.PercentBps,
		MinUnitPriceMinor: r.MinUnitPriceMinor,
		MaxUnitPriceMinor: r.MaxUnitPriceMinor,
		MinItemCount:      uint32(r.MinItemCount),
		MaxItemCount:      uint32(r.MaxItemCount),
		TargetBusinessKey: r.TargetBusinessKey,
		ValidityDays:      uint32(r.ValidityDays),
		Name:              r.Name,
		Description:       r.Description,
		NaturalDay:        r.NaturalDay == 1,
		Enabled:           r.Enabled == 1,
	}
}

func (r *couponPoolEntryRow) toProto() *marketing.CouponPoolEntry {
	return &marketing.CouponPoolEntry{
		Id:                  uint64(r.ID),
		TemplateId:          uint64(r.TemplateID),
		TemplateName:        r.TemplateName,
		Count:               uint32(r.Count),
		DrawCount:           uint32(r.DrawCount),
		StartAtUnixMillis:   r.StartAt,
		Enabled:             r.Enabled == 1,
		CreatedAtUnixMillis: toUnixMillis(r.CreatedAt),
		UpdatedAtUnixMillis: toUnixMillis(r.UpdatedAt),
		RemainingCount:      uint32(r.RemainingCount),
	}
}

func (r *couponLedgerRow) toProto() *marketing.CouponLedgerEntry {
	return &marketing.CouponLedgerEntry{
		Id:                  uint64(r.ID),
		EntryId:             uint64(r.EntryID),
		UserCouponId:        uint64(r.UserCouponID),
		UserId:              uint64(r.UserID),
		EventType:           r.EventType,
		Delta:               r.Delta,
		BeforeCount:         uint32(r.BeforeCount),
		AfterCount:          uint32(r.AfterCount),
		BeforeStatus:        r.BeforeStatus,
		AfterStatus:         r.AfterStatus,
		OperatorType:        r.OperatorType,
		OperatorId:          uint64(r.OperatorID),
		OrderId:             r.OrderID,
		Remark:              r.Remark,
		CreatedAtUnixMillis: toUnixMillis(r.CreatedAt),
	}
}

func boolToInt(value bool) int32 {
	if value {
		return 1
	}
	return 0
}

func validateCouponTemplate(tpl *marketing.CouponTemplate) error {
	if tpl == nil {
		return fmt.Errorf("template 不能为空")
	}
	if tpl.TemplateId == 0 {
		return fmt.Errorf("templateId 必须大于 0")
	}
	if tpl.Name == "" {
		return fmt.Errorf("名称不能为空")
	}
	if !couponCurrencyRe.MatchString(tpl.Currency) {
		return fmt.Errorf("currency 必须为 3 位大写字母")
	}
	if tpl.MinGrossMinor < 0 || tpl.MinUnitPriceMinor < 0 || tpl.MaxUnitPriceMinor < 0 {
		return fmt.Errorf("金额不能为负")
	}
	if tpl.MaxUnitPriceMinor > 0 && tpl.MinUnitPriceMinor > tpl.MaxUnitPriceMinor {
		return fmt.Errorf("最低单价不能高于最高单价")
	}
	if tpl.MaxItemCount > 0 && tpl.MinItemCount > tpl.MaxItemCount {
		return fmt.Errorf("最低件数不能高于最高件数")
	}
	if tpl.TargetBusinessKey != "" && !couponBusinessKeyRe.MatchString(tpl.TargetBusinessKey) {
		return fmt.Errorf("targetBusinessKey 格式不合法")
	}
	switch tpl.Kind {
	case marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_FIXED_MINOR,
		marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_CUSTOM_MINOR:
		if tpl.AmountMinor <= 0 {
			return fmt.Errorf("面额必须大于 0")
		}
	case marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_PERCENT_BPS:
		if tpl.PercentBps <= 0 || tpl.PercentBps > 10000 {
			return fmt.Errorf("折扣比例必须在 1..10000 之间")
		}
	case marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_FREE:
	default:
		return fmt.Errorf("不支持的券类型")
	}
	return nil
}

func checkCouponCustomAmount(tpl *marketing.CouponTemplate, custom int64) error {
	if tpl.Kind != marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_CUSTOM_MINOR {
		if custom != 0 {
			return fmt.Errorf("非自定义券不能指定金额")
		}
		return nil
	}
	if custom <= 0 {
		return fmt.Errorf("自定义券必须指定金额")
	}
	if custom > tpl.AmountMinor {
		return fmt.Errorf("自定义金额不能超过模板面额")
	}
	return nil
}

func consoleTemplateNo(templateID uint64) string {
	return fmt.Sprintf("CONSOLE-%d", templateID)
}

func ensurePlayerCouponTemplate(tx *gorm.DB, tenant uint64, tpl *marketing.CouponTemplate) error {
	value := tpl.AmountMinor
	if tpl.Kind == marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_PERCENT_BPS {
		value = int64(tpl.PercentBps)
	}
	status := int32(couponTemplateStatusPublished)
	if !tpl.Enabled {
		status = couponTemplateStatusSuspended
	}
	return tx.Table("coupon_templates").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			"name":       gorm.Expr("VALUES(name)"),
			"kind":       gorm.Expr("VALUES(kind)"),
			"value":      gorm.Expr("VALUES(value)"),
			"min_gross":  gorm.Expr("VALUES(min_gross)"),
			"status":     gorm.Expr("VALUES(status)"),
			"updated_at": gorm.Expr("NOW()"),
		})}).
		Create(map[string]any{
			"tenant_id": tenant, "template_no": consoleTemplateNo(tpl.TemplateId),
			"name": tpl.Name, "kind": int32(tpl.Kind), "value": value,
			"min_gross": tpl.MinGrossMinor, "status": status,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error
}

func lockCouponPoolEntry(tx *gorm.DB, tenant, id uint64) (*couponPoolEntryRow, error) {
	var row couponPoolEntryRow
	if err := tx.Raw(`SELECT id, template_id, count, remaining_count, draw_count, start_at, enabled, created_at, updated_at
		FROM coupon_pool_entries WHERE tenant_id=? AND id=? FOR UPDATE`, tenant, id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}
