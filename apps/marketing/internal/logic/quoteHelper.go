package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const (
	quoteTTL = 15 * time.Minute // 报价锁有效期
)

type quoteRow struct {
	ID                int64     `gorm:"column:id"`
	QuoteToken        string    `gorm:"column:quote_token"`
	RequestID         string    `gorm:"column:request_id"`
	UserID            int64     `gorm:"column:user_id"`
	BoxID             int64     `gorm:"column:box_id"`
	GrossFen          int64     `gorm:"column:gross_fen"`
	CouponNo          string    `gorm:"column:coupon_no"`
	CouponDiscountFen int64     `gorm:"column:coupon_discount_fen"`
	EntitlementNo     string    `gorm:"column:entitlement_no"`
	UseLoyaltyOffset  bool      `gorm:"column:use_loyalty_offset"`
	LoyaltyPoints     int64     `gorm:"column:loyalty_points_debit"`
	LoyaltyFen        int64     `gorm:"column:loyalty_fen"`
	PayableFen        int64     `gorm:"column:payable_fen"`
	CashFen           int64     `gorm:"column:cash_fen"`
	Status            int32     `gorm:"column:status"`
	ExpiresAt         time.Time `gorm:"column:expires_at"`
	CreatedAt         time.Time `gorm:"column:created_at"`
	UpdatedAt         time.Time `gorm:"column:updated_at"`
}

type userCouponRow struct {
	ID                int64      `gorm:"column:id"`
	CouponNo          string     `gorm:"column:coupon_no"`
	UserID            int64      `gorm:"column:user_id"`
	TemplateNo        string     `gorm:"column:template_no"`
	PoolEntryID       int64      `gorm:"column:pool_entry_id"`
	CustomAmountMinor int64      `gorm:"column:custom_amount_minor"`
	Status            int32      `gorm:"column:status"`
	LockedBy          string     `gorm:"column:locked_by"`
	ExpiresAt         *time.Time `gorm:"column:expires_at"`
}

type couponTemplateRow struct {
	TemplateNo string `gorm:"column:template_no"`
	Name       string `gorm:"column:name"`
	Kind       int32  `gorm:"column:kind"`
	Value      int64  `gorm:"column:value"`
	MinGross   int64  `gorm:"column:min_gross"`
	Status     int32  `gorm:"column:status"`
}

type entitlementRow struct {
	ID            int64  `gorm:"column:id"`
	EntitlementNo string `gorm:"column:entitlement_no"`
	UserID        int64  `gorm:"column:user_id"`
	BoxID         int64  `gorm:"column:box_id"`
	Status        int32  `gorm:"column:status"`
	LockedBy      string `gorm:"column:locked_by"`
}

func quoteToken(requestID string) string {
	return "q_" + requestID
}

func quoteStateBlob(q *quoteRow, status int32) json.RawMessage {
	if q == nil {
		return json.RawMessage(`{}`)
	}
	return store.QuoteBlob(q.QuoteToken, q.RequestID, q.UserID, q.BoxID,
		q.GrossFen, q.PayableFen, q.CashFen, status)
}

func userCouponStateBlob(couponNo string, status int32) json.RawMessage {
	blob, _ := json.Marshal(map[string]any{"couponNo": couponNo, "status": status})
	return blob
}

func entitlementStateBlob(entitlementNo string, status int32) json.RawMessage {
	blob, _ := json.Marshal(map[string]any{"entitlementNo": entitlementNo, "status": status})
	return blob
}

func quoteStatusName(status int32) string {
	switch status {
	case quoteStatusOpen:
		return "OPEN"
	case quoteStatusLocked:
		return "LOCKED"
	case quoteStatusUsed:
		return "USED"
	case quoteStatusReleased:
		return "RELEASED"
	case quoteStatusExpired:
		return "EXPIRED"
	default:
		return "UNKNOWN"
	}
}

func loadQuote(ctx context.Context, db *gorm.DB, tenant int64, token string, forUpdate bool) (*quoteRow, error) {
	q := db.WithContext(ctx).Table("quote_locks").
		Select(`id, quote_token, request_id, user_id, box_id, gross_fen, coupon_no,
			coupon_discount_fen, entitlement_no, use_loyalty_offset, loyalty_points_debit, loyalty_fen,
			payable_fen, cash_fen, status, expires_at, created_at, updated_at`).
		Where("tenant_id = ? AND quote_token = ?", tenant, token)
	if forUpdate {
		q = q.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var row quoteRow
	res := q.Limit(1).Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func loadQuoteByRequest(ctx context.Context, db *gorm.DB, tenant int64, requestID string) (*quoteRow, error) {
	var row quoteRow
	res := db.WithContext(ctx).Table("quote_locks").
		Select(`id, quote_token, request_id, user_id, box_id, gross_fen, coupon_no,
			coupon_discount_fen, entitlement_no, use_loyalty_offset, loyalty_points_debit, loyalty_fen,
			payable_fen, cash_fen, status, expires_at, created_at, updated_at`).
		Where("tenant_id = ? AND request_id = ?", tenant, requestID).
		Limit(1).
		Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &row, nil
}

func loadUserCoupon(ctx context.Context, db *gorm.DB, tenant, userID, couponID int64) (*userCouponRow, *couponTemplateRow, error) {
	var uc userCouponRow
	res := db.WithContext(ctx).Table("user_coupons").
		Select(`id, coupon_no, user_id, template_no, pool_entry_id, custom_amount_minor, status, locked_by, expires_at`).
		Where("tenant_id = ? AND user_id = ? AND id = ?", tenant, userID, couponID).
		Limit(1).
		Scan(&uc)
	if res.Error != nil {
		return nil, nil, res.Error
	}
	if res.RowsAffected == 0 || uc.ID == 0 {
		return nil, nil, gorm.ErrRecordNotFound
	}
	var tpl couponTemplateRow
	res = db.WithContext(ctx).Table("coupon_templates").
		Select("template_no, name, kind, value, min_gross, status").
		Where("tenant_id = ? AND template_no = ?", tenant, uc.TemplateNo).
		Limit(1).
		Scan(&tpl)
	if res.Error != nil {
		return nil, nil, res.Error
	}
	if res.RowsAffected == 0 || tpl.TemplateNo == "" {
		return nil, nil, gorm.ErrRecordNotFound
	}
	return &uc, &tpl, nil
}

func loadUserCouponByNo(ctx context.Context, db *gorm.DB, tenant, userID int64, couponNo string) (*userCouponRow, error) {
	var uc userCouponRow
	res := db.WithContext(ctx).Table("user_coupons").
		Select(`id, coupon_no, user_id, template_no, pool_entry_id, custom_amount_minor, status, locked_by, expires_at`).
		Where("tenant_id = ? AND user_id = ? AND coupon_no = ?", tenant, userID, couponNo).
		Limit(1).
		Scan(&uc)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 || uc.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return &uc, nil
}

func couponDiscountFen(gross int64, kind int32, value, custom int64) (int64, error) {
	if gross <= 0 {
		return 0, nil
	}
	var discount int64
	switch kind {
	case playerCouponKindFixedMinor:
		discount = value
	case playerCouponKindPercentBps:
		if value < 0 || value > 10000 {
			return 0, fmt.Errorf("invalid percent coupon value")
		}
		discount = gross - gross*value/10000
	case playerCouponKindFree:
		discount = gross
	case playerCouponKindCustomMinor:
		discount = custom
		if discount <= 0 {
			discount = value
		}
	default:
		return 0, fmt.Errorf("unsupported coupon kind: %d", kind)
	}
	if discount < 0 {
		discount = 0
	}
	if discount > gross {
		discount = gross
	}
	return discount, nil
}

func loadLoyaltyConfig(ctx context.Context, svcCtx *svc.ServiceContext, tenant int64) (pointsPerYuan, maxRatioBps int64, err error) {
	pointsPerYuan, maxRatioBps = 10, 7000
	var row struct {
		PointsPerYuan int64 `gorm:"column:points_per_yuan"`
		MaxRatioBps   int64 `gorm:"column:max_ratio_bps"`
	}
	if err := svcCtx.DB.WithContext(ctx).Table("loyalty_offset_config").
		Select("points_per_yuan, max_ratio_bps").
		Where("tenant_id = ? AND status = ?", tenant, loyaltyOffsetConfigStatusEnabled).
		Order("id").
		Limit(1).
		Scan(&row).Error; err != nil {
		return 0, 0, err
	}
	if row.PointsPerYuan > 0 {
		pointsPerYuan = row.PointsPerYuan
	}
	if row.MaxRatioBps > 0 && row.MaxRatioBps <= 10000 {
		maxRatioBps = row.MaxRatioBps
	}
	return pointsPerYuan, maxRatioBps, nil
}

func writeCouponLedger(ctx context.Context, tx *gorm.DB, tenant int64, uc *userCouponRow, eventType string, beforeStatus, afterStatus int32, quoteToken, remark string) error {
	return tx.WithContext(ctx).Table("coupon_ledger").Create(map[string]any{
		"entry_id": uc.PoolEntryID, "user_coupon_id": uc.ID, "user_id": uc.UserID,
		"event_type": eventType, "delta": 0, "before_count": 0, "after_count": 0,
		"before_status": beforeStatus, "after_status": afterStatus,
		"operator_type": "SYSTEM", "operator_id": 0, "order_id": quoteToken,
		"remark": remark, "created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
	}).Error
}

func toQuoteCheckoutResp(row *quoteRow, balance, rate, maxFen int64) *marketing.QuoteCheckoutResp {
	return &marketing.QuoteCheckoutResp{
		QuoteToken:          row.QuoteToken,
		GrossFen:            row.GrossFen,
		CouponDiscountFen:   row.CouponDiscountFen,
		CouponNo:            row.CouponNo,
		LoyaltyPointsDebit:  row.LoyaltyPoints,
		LoyaltyFen:          row.LoyaltyFen,
		PayableFen:          row.PayableFen,
		CashFen:             row.CashFen,
		LoyaltyPointBalance: balance,
		LoyaltyOffsetRate:   rate,
		LoyaltyMaxFen:       maxFen,
	}
}

func toGetQuoteResp(row *quoteRow) *marketing.GetQuoteResp {
	return &marketing.GetQuoteResp{
		QuoteToken: row.QuoteToken,
		Status:     quoteStatusName(row.Status),
		UserId:     row.UserID,
		GrossFen:   row.GrossFen,
		BoxId:      row.BoxID,
		PayableFen: row.PayableFen,
		CouponNo:   row.CouponNo,
	}
}
