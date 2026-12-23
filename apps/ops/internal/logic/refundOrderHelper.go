package logic

import (
	"context"
	"strings"
	"time"

	"gorm.io/gorm"
)

const (
	RefundSourceUser  = "user"
	RefundSourceAdmin = "admin"

	RefundWalletNone     int32 = 0
	RefundWalletDebited  int32 = 1
	RefundWalletReverted int32 = 2
)

type refundAutoConfigSnapshot struct {
	RemainingAmountFen int64
	AuditLimitFen      int64
	DelaySeconds       int64
	AlternateCount     int64
	AlternateAmountFen int64
}

func normalizeRefundSource(source string) string {
	switch strings.ToLower(strings.TrimSpace(source)) {
	case RefundSourceAdmin:
		return RefundSourceAdmin
	case "", RefundSourceUser:
		return RefundSourceUser
	default:
		return strings.TrimSpace(source)
	}
}

func refundSourceText(source string) string {
	switch normalizeRefundSource(source) {
	case RefundSourceAdmin:
		return "后台退款"
	case RefundSourceUser:
		return "用户申请"
	default:
		return ""
	}
}

func refundAutoModeText(mode string) string {
	switch mode {
	case "primary":
		return "自动审核"
	case "alternate":
		return "备用自动审核"
	default:
		return ""
	}
}

func refundBusinessTypeText(businessType string) string {
	switch businessType {
	case "miniapp_recharge":
		return "小程序充值"
	case "wallet_recharge":
		return "钱包充值"
	case "recharge":
		return "充值"
	case "mock_recharge":
		return "模拟充值"
	default:
		return businessType
	}
}

// storedRefundStatusFromTask maps admin_refund_orders.status onto
// stored_value_refunds.status: 1=init, 2=processing, 3=refunded, 4=failed.
func storedRefundStatusFromTask(taskStatus int32) int32 {
	switch taskStatus {
	case RefundOrderStatusPending:
		return 1
	case RefundOrderStatusSuccess:
		return 3
	case RefundOrderStatusRejected:
		return 4
	default:
		return 2
	}
}

func paymentAccountType(method int32, provider string) string {
	switch method {
	case 2:
		return "ALIPAY"
	case 3:
		return "WECHAT"
	case 4:
		return "BANK_CARD"
	}
	switch strings.ToLower(strings.TrimSpace(provider)) {
	case "alipay":
		return "ALIPAY"
	case "wechat":
		return "WECHAT"
	case "bank":
		return "BANK_CARD"
	default:
		return "EXTERNAL"
	}
}

func loadPaymentAccountType(ctx context.Context, db *gorm.DB, tenant uint64, orderNo string) string {
	var row struct {
		Method   int32  `gorm:"column:method"`
		Provider string `gorm:"column:provider"`
	}
	if db == nil || strings.TrimSpace(orderNo) == "" {
		return "EXTERNAL"
	}
	_ = db.WithContext(ctx).Raw(`SELECT method, provider FROM gacha_assets.payment_orders
		WHERE tenant_id=? AND request_id=? LIMIT 1`, tenant, orderNo).Scan(&row).Error
	return paymentAccountType(row.Method, row.Provider)
}

func refundAutoApproveAt(cfg refundAutoConfigSnapshot, amount int64, now time.Time) *time.Time {
	if amount <= 0 {
		return nil
	}
	eligible := (cfg.AuditLimitFen > 0 && amount <= cfg.AuditLimitFen && cfg.RemainingAmountFen >= amount) ||
		(cfg.AlternateCount > 0 && amount <= cfg.AlternateAmountFen)
	if !eligible {
		return nil
	}
	delay := cfg.DelaySeconds
	if delay < 0 {
		delay = 0
	}
	at := now.Add(time.Duration(delay) * time.Second)
	return &at
}

func loadRefundAutoConfig(ctx context.Context, db *gorm.DB, tenant uint64) (refundAutoConfigSnapshot, error) {
	var row refundAutoConfigSnapshot
	if db == nil {
		return row, nil
	}
	err := db.WithContext(ctx).Raw(`SELECT remaining_amount_fen, audit_limit_fen, delay_seconds,
		alternate_count, alternate_amount_fen FROM refund_auto_config
		WHERE id=1 AND tenant_id=? LIMIT 1`, tenant).Scan(&row).Error
	return row, err
}

func reserveAutoRefundBudget(ctx context.Context, db *gorm.DB, tenant uint64, amount int64) (string, bool, error) {
	if amount <= 0 || db == nil {
		return "", false, nil
	}
	primary := db.WithContext(ctx).Exec(`UPDATE refund_auto_config
		SET remaining_amount_fen=remaining_amount_fen-?, updated_at=NOW()
		WHERE id=1 AND tenant_id=? AND audit_limit_fen>0 AND audit_limit_fen>=? AND remaining_amount_fen>=?`,
		amount, tenant, amount, amount)
	if primary.Error != nil {
		return "", false, primary.Error
	}
	if primary.RowsAffected == 1 {
		return "primary", true, nil
	}
	alternate := db.WithContext(ctx).Exec(`UPDATE refund_auto_config
		SET alternate_count=alternate_count-1, updated_at=NOW()
		WHERE id=1 AND tenant_id=? AND alternate_count>0 AND alternate_amount_fen>=?`,
		tenant, amount)
	if alternate.Error != nil {
		return "", false, alternate.Error
	}
	if alternate.RowsAffected == 1 {
		return "alternate", true, nil
	}
	return "", false, nil
}

func restoreAutoRefundBudget(ctx context.Context, db *gorm.DB, tenant uint64, mode string, amount int64) {
	if db == nil {
		return
	}
	switch mode {
	case "primary":
		if amount > 0 {
			_ = db.WithContext(ctx).Exec(`UPDATE refund_auto_config
				SET remaining_amount_fen=remaining_amount_fen+?, updated_at=NOW()
				WHERE id=1 AND tenant_id=?`, amount, tenant).Error
		}
	case "alternate":
		_ = db.WithContext(ctx).Exec(`UPDATE refund_auto_config
			SET alternate_count=alternate_count+1, updated_at=NOW()
			WHERE id=1 AND tenant_id=?`, tenant).Error
	}
}

func syncStoredRefundRow(ctx context.Context, db *gorm.DB, tenant uint64, orderNo string, userID uint64,
	amount int64, status int32, remark string, createdAt, refundedAt *time.Time) error {
	orderNo = strings.TrimSpace(orderNo)
	if db == nil || orderNo == "" {
		return nil
	}
	accountType := loadPaymentAccountType(ctx, db, tenant, orderNo)
	remark = truncate(remark, 255)
	var refundedArg any
	if status == 3 {
		value := time.Now().UTC()
		if refundedAt != nil {
			value = *refundedAt
		}
		refundedArg = value
	}
	var existing struct {
		ID uint64 `gorm:"column:id"`
	}
	res := db.WithContext(ctx).Raw(`SELECT id FROM gacha_assets.stored_value_refunds
		WHERE tenant_id=? AND order_no=? LIMIT 1`, tenant, orderNo).Scan(&existing)
	if res.Error != nil {
		return res.Error
	}
	if existing.ID == 0 {
		created := time.Now().UTC()
		if createdAt != nil {
			created = *createdAt
		}
		return db.WithContext(ctx).Exec(`INSERT INTO gacha_assets.stored_value_refunds
			(tenant_id, order_no, user_id, amount_fen, account_type, account_no, status, refunded_at,
			 remark, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, '', ?, ?, ?, ?, NOW())`,
			tenant, orderNo, userID, amount, accountType, status, refundedArg, remark, created).Error
	}
	return db.WithContext(ctx).Exec(`UPDATE gacha_assets.stored_value_refunds
		SET user_id=?, amount_fen=?, account_type=?, status=?, refunded_at=?, remark=?, updated_at=NOW()
		WHERE id=? AND tenant_id=?`,
		userID, amount, accountType, status, refundedArg, remark, existing.ID, tenant).Error
}
