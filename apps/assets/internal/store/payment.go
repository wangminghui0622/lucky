package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type Payment struct {
	RequestID       string     `gorm:"column:request_id"`
	UserID          int64      `gorm:"column:user_id"`
	AmountFen       int64      `gorm:"column:amount_fen"`
	Method          int32      `gorm:"column:method"`
	Provider        string     `gorm:"column:provider"`
	ProviderOrderID string     `gorm:"column:provider_order_id"`
	Status          int32      `gorm:"column:status"`
	PayURL          string     `gorm:"column:pay_url"`
	Metadata        string     `gorm:"column:metadata_json"`
	PayParams       string     `gorm:"column:pay_params_json"`
	ExpireAt        time.Time  `gorm:"column:expire_at"`
	PaidAt          *time.Time `gorm:"column:paid_at"`
	CreatedAt       time.Time  `gorm:"column:created_at"`
}

func paymentProvider(method int32) string {
	switch method {
	case 2:
		return "alipay"
	case 3:
		return "wechat"
	case 4:
		return "bank"
	default:
		return "wallet"
	}
}

func (s *Store) CreatePayment(ctx context.Context, requestID string, userID, amountFen int64, method int32, subject, provider, providerOrderID, payURL, metadata, payParams string, expireAt time.Time) (*Payment, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || userID <= 0 || amountFen <= 0 || method < 2 || method > 4 {
		return nil, fmt.Errorf("%w: invalid payment request", ErrInvalid)
	}
	if expireAt.IsZero() || !expireAt.After(time.Now()) {
		expireAt = time.Now().Add(15 * time.Minute)
	}
	if existing, err := s.getPayment(ctx, tenant, requestID, false); err == nil {
		if existing.UserID != userID || existing.AmountFen != amountFen || existing.Method != method ||
			existing.Metadata != metadata {
			return nil, ErrConflict
		}
		return existing, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Table("payment_orders").Create(map[string]any{
			"tenant_id": tenant, "request_id": requestID, "user_id": userID, "amount_fen": amountFen,
			"method": method, "provider": provider, "provider_order_id": providerOrderID,
			"status": PaymentOrderCreated, "pay_url": payURL, "metadata_json": metadata,
			"pay_params_json": payParams, "expire_at": expireAt, "paid_at": nil,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
			return err
		}
		if err := s.kernel.EnsureTx(ctx, tx,
			s.assetRef(tenant, PaymentOrderAggregateType, requestID), PaymentOrderCreated,
			paymentBlob(requestID, userID, amountFen, method, PaymentOrderCreated)); err != nil {
			return err
		}
		return saveOutbox(ctx, tx, tenant, "payment:"+requestID+":created", requestID, "payment.created", map[string]any{
			"request_id": requestID, "user_id": userID, "amount_fen": amountFen, "method": method,
			"provider": provider, "subject": subject, "expire_at": expireAt.Unix(),
		})
	})
	if err != nil {
		if existing, e := s.getPayment(ctx, tenant, requestID, false); e == nil {
			return existing, nil
		}
		return nil, err
	}
	notifyOutbox()
	return s.getPayment(ctx, tenant, requestID, false)
}

func (s *Store) GetPayment(ctx context.Context, requestID string) (*Payment, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	return s.getPayment(ctx, tenant, requestID, false)
}

// FindPaymentByProviderOrder resolves a channel callback's out_trade_no when
// it differs from the business request_id (for example, sanitized Alipay order
// numbers). The REPLACE branch also covers callbacks received after paid rows
// have stored the channel trade_no in provider_order_id.
func (s *Store) FindPaymentByProviderOrder(ctx context.Context, provider, providerOrderID string) (*Payment, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	provider = strings.TrimSpace(provider)
	providerOrderID = strings.TrimSpace(providerOrderID)
	if provider == "" || providerOrderID == "" {
		return nil, ErrNotFound
	}
	var p Payment
	selectColumns := "request_id, user_id, amount_fen, method, provider, provider_order_id, status, pay_url, metadata_json, pay_params_json, expire_at, paid_at, created_at"
	res := s.db.WithContext(ctx).Table("payment_orders").
		Select(selectColumns).
		Where("tenant_id = ? AND provider = ? AND (provider_order_id = ? OR request_id = ?)",
			tenant, provider, providerOrderID, providerOrderID).
		Limit(1).Find(&p)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected > 0 {
		return &p, nil
	}
	res = s.db.WithContext(ctx).Table("payment_orders").
		Select(selectColumns).
		Where("tenant_id = ? AND provider = ? AND REPLACE(request_id, '-', '_') = ?",
			tenant, provider, providerOrderID).
		Limit(1).Find(&p)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &p, nil
}

func (s *Store) getPayment(ctx context.Context, tenant int64, requestID string, forUpdate bool) (*Payment, error) {
	return getPaymentWithDB(ctx, s.db, tenant, requestID, forUpdate)
}

func (s *Store) getPaymentTx(ctx context.Context, tx *gorm.DB, tenant int64, requestID string, forUpdate bool) (*Payment, error) {
	return getPaymentWithDB(ctx, tx, tenant, requestID, forUpdate)
}

func getPaymentWithDB(ctx context.Context, db *gorm.DB, tenant int64, requestID string, forUpdate bool) (*Payment, error) {
	query := db.WithContext(ctx).Table("payment_orders").
		Select("request_id, user_id, amount_fen, method, provider, provider_order_id, status, pay_url, metadata_json, pay_params_json, expire_at, paid_at, created_at").
		Where("tenant_id = ? AND request_id = ?", tenant, requestID)
	if forUpdate {
		query = query.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	var p Payment
	res := query.Limit(1).Find(&p)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &p, nil
}

// MarkPaymentPaid 处理渠道回调：先落回调流水，再幂等地把支付单置为 PAID。
func (s *Store) MarkPaymentPaid(ctx context.Context, provider, paymentID, requestID, providerEventID, payload string) (*Payment, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	paymentID = strings.TrimSpace(paymentID)
	requestID = strings.TrimSpace(requestID)
	provider = strings.TrimSpace(provider)
	if paymentID == "" {
		paymentID = requestID
	}
	if requestID == "" || provider == "" {
		return nil, fmt.Errorf("%w: provider/request_id required", ErrInvalid)
	}

	var paid *Payment
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Table("payment_callbacks").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"id": gorm.Expr("id")})}).
			Create(map[string]any{
				"tenant_id": tenant, "payment_id": paymentID, "request_id": requestID, "provider": provider,
				"provider_event_id": providerEventID, "payload": payload, "status": PaymentCallbackReceived,
				"created_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
		p, err := s.getPaymentTx(ctx, tx, tenant, requestID, true)
		if err != nil {
			return err
		}
		if p.Method < 2 || p.Method > 4 {
			return ErrConflict
		}
		if p.Status == PaymentOrderPaid {
			paid = p
			return nil
		}
		if p.Status != PaymentOrderCreated && p.Status != PaymentOrderPaying {
			return ErrConflict
		}
		updates := map[string]any{
			"status": PaymentOrderPaid, "paid_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}
		if paymentID != "" && paymentID != requestID && paymentID != p.ProviderOrderID {
			// Keep the channel transaction id for reconciliation and refunds.
			updates["provider_order_id"] = paymentID
			p.ProviderOrderID = paymentID
		}
		if err := tx.WithContext(ctx).Table("payment_orders").
			Where("tenant_id = ? AND request_id = ?", tenant, requestID).
			Updates(updates).Error; err != nil {
			return err
		}
		if err := s.applyAssetTransition(ctx, tx,
			s.assetRef(tenant, PaymentOrderAggregateType, requestID), p.Status, PaymentOrderPaid,
			paymentBlob(requestID, p.UserID, p.AmountFen, p.Method, PaymentOrderPaid), "payment paid", "assets"); err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Table("payment_callbacks").
			Where("tenant_id = ? AND payment_id = ? AND request_id = ?", tenant, paymentID, requestID).
			Update("status", PaymentCallbackProcessed).Error; err != nil {
			return err
		}
		if err := saveOutbox(ctx, tx, tenant, "payment:"+requestID+":paid", requestID, "payment.paid", map[string]any{
			"request_id": requestID, "payment_id": paymentID, "provider": provider, "status": PaymentOrderPaid,
		}); err != nil {
			return err
		}
		p.Status = PaymentOrderPaid
		paid = p
		return nil
	})
	if err != nil {
		return nil, err
	}
	notifyOutbox()
	return paid, nil
}

type Refund struct {
	RequestID        string    `gorm:"column:request_id"`
	PaymentID        string    `gorm:"column:payment_id"`
	AmountFen        int64     `gorm:"column:amount_fen"`
	Status           int32     `gorm:"column:status"`
	Reason           string    `gorm:"column:reason"`
	ProviderRefundID string    `gorm:"column:provider_refund_id"`
	CreatedAt        time.Time `gorm:"column:created_at"`
}

func (s *Store) Refund(ctx context.Context, requestID, paymentID string, amountFen int64, reason, providerRefundID string) (*Refund, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	paymentID = strings.TrimSpace(paymentID)
	if requestID == "" || paymentID == "" || amountFen <= 0 {
		return nil, fmt.Errorf("%w: invalid refund request", ErrInvalid)
	}
	if existing, err := s.getRefund(ctx, tenant, requestID); err == nil {
		if existing.PaymentID != paymentID || existing.AmountFen != amountFen {
			return nil, ErrConflict
		}
		return existing, nil
	} else if err != ErrNotFound {
		return nil, err
	}

	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		p, err := s.getPaymentTx(ctx, tx, tenant, paymentID, true)
		if err != nil {
			return err
		}
		if p.Status != PaymentOrderPaid {
			return fmt.Errorf("%w: payment is not refundable", ErrConflict)
		}
		if amountFen > p.AmountFen {
			return fmt.Errorf("%w: refund amount exceeds payment", ErrInvalid)
		}
		providerRefundID := strings.TrimSpace(providerRefundID)
		if providerRefundID == "" {
			providerRefundID = "mock-refund-" + requestID
		}
		if err := tx.WithContext(ctx).Table("refunds").Create(map[string]any{
			"tenant_id": tenant, "request_id": requestID, "payment_id": paymentID, "amount_fen": amountFen,
			"status": RefundSucceeded, "reason": reason, "provider_refund_id": providerRefundID,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Table("payment_orders").
			Where("tenant_id = ? AND request_id = ?", tenant, paymentID).
			Updates(map[string]any{"status": PaymentOrderRefunded, "updated_at": gorm.Expr("NOW()")}).Error; err != nil {
			return err
		}
		if err := s.applyAssetTransition(ctx, tx,
			s.assetRef(tenant, PaymentOrderAggregateType, p.RequestID), PaymentOrderPaid, PaymentOrderRefunded,
			paymentBlob(p.RequestID, p.UserID, p.AmountFen, p.Method, PaymentOrderRefunded), "payment refunded", "assets"); err != nil {
			return err
		}
		return saveOutbox(ctx, tx, tenant, "payment.refunded:"+requestID, requestID, "payment.refunded", map[string]any{
			"request_id": requestID, "payment_id": paymentID, "amount_fen": amountFen, "reason": reason,
		})
	})
	if err != nil {
		if existing, e := s.getRefund(ctx, tenant, requestID); e == nil {
			return existing, nil
		}
		return nil, err
	}
	notifyOutbox()
	return s.getRefund(ctx, tenant, requestID)
}

func (s *Store) GetRefund(ctx context.Context, requestID string) (*Refund, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	return s.getRefund(ctx, tenant, requestID)
}

func (s *Store) getRefund(ctx context.Context, tenant int64, requestID string) (*Refund, error) {
	var r Refund
	res := s.db.WithContext(ctx).Table("refunds").
		Select("request_id, payment_id, amount_fen, status, reason, provider_refund_id, created_at").
		Where("tenant_id = ? AND request_id = ?", tenant, requestID).
		Limit(1).
		Find(&r)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &r, nil
}
