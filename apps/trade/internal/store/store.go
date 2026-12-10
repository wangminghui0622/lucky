package store

import (
	"context"
	"errors"
	"time"

	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrConflict        = errors.New("conflict")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

type Order struct {
	ID                   int64     `gorm:"column:id;primaryKey"`
	TenantID             int64     `gorm:"column:tenant_id"`
	RequestID            string    `gorm:"column:request_id"`
	IdempotencyKey       string    `gorm:"column:idempotency_key"`
	RequestHash          string    `gorm:"column:request_hash"`
	UserID               int64     `gorm:"column:user_id"`
	PoolID               int64     `gorm:"column:pool_id"`
	Mode                 int32     `gorm:"column:mode"`
	Count                int32     `gorm:"column:count"`
	AmountFen            int64     `gorm:"column:amount_fen"`
	QuoteToken           string    `gorm:"column:quote_token"`
	GrossFen             int64     `gorm:"column:gross_fen"`
	UserCouponID         int64     `gorm:"column:user_coupon_id"`
	CouponNo             string    `gorm:"column:coupon_no"`
	CouponDiscountFen    int64     `gorm:"column:coupon_discount_fen"`
	UseLoyaltyOffset     bool      `gorm:"column:use_loyalty_offset"`
	LoyaltyPointsDebit   int64     `gorm:"column:loyalty_points_debit"`
	LoyaltyFen           int64     `gorm:"column:loyalty_fen"`
	PayableFen           int64     `gorm:"column:payable_fen"`
	CashFen              int64     `gorm:"column:cash_fen"`
	EligibilityFactsJSON string    `gorm:"column:eligibility_facts_json"`
	RiskInputJSON        string    `gorm:"column:risk_input_json"`
	PaymentMethod        int32     `gorm:"column:payment_method"`
	PaymentStatus        int32     `gorm:"column:payment_status"`
	OrderStatus          int32     `gorm:"column:order_status"`
	PaymentID            string    `gorm:"column:payment_id"`
	EngineSeed           string    `gorm:"column:engine_seed"`
	ExpireAt             time.Time `gorm:"column:expire_at"`
	CreatedAt            time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt            time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (Order) TableName() string {
	return "orders"
}

type OrderStateLog struct {
	ID         int64     `gorm:"column:id;primaryKey"`
	TenantID   int64     `gorm:"column:tenant_id"`
	RequestID  string    `gorm:"column:request_id"`
	FromStatus int32     `gorm:"column:from_status"`
	ToStatus   int32     `gorm:"column:to_status"`
	Reason     string    `gorm:"column:reason"`
	Operator   string    `gorm:"column:operator"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
}

func (OrderStateLog) TableName() string {
	return "order_state_logs"
}

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, ErrUnauthenticated
	}
	return id, nil
}

func (s *Store) Get(ctx context.Context, requestID string) (*Order, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var order Order
	if err := s.db.WithContext(ctx).
		Where("tenant_id = ? AND request_id = ?", tenant, requestID).
		First(&order).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &order, nil
}

// QuoteContext 是营销报价中与订单结算相关的快照。
type QuoteContext struct {
	QuoteToken         string
	GrossFen           int64
	UserCouponID       int64
	CouponNo           string
	CouponDiscountFen  int64
	UseLoyaltyOffset   bool
	LoyaltyPointsDebit int64
	LoyaltyFen         int64
	PayableFen         int64
	CashFen            int64
}

// SaveQuote 在订单进入资金处理前持久化报价快照，保证重试可复用同一报价。
func (s *Store) SaveQuote(ctx context.Context, requestID string, quote QuoteContext) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Model(&Order{}).
		Where("tenant_id = ? AND request_id = ? AND order_status IN (?, ?)",
			tenant, requestID, OrderStatusCreated, OrderStatusReserved).
		Updates(map[string]any{
			"amount_fen":           quote.PayableFen,
			"quote_token":          quote.QuoteToken,
			"gross_fen":            quote.GrossFen,
			"user_coupon_id":       quote.UserCouponID,
			"coupon_no":            quote.CouponNo,
			"coupon_discount_fen":  quote.CouponDiscountFen,
			"use_loyalty_offset":   quote.UseLoyaltyOffset,
			"loyalty_points_debit": quote.LoyaltyPointsDebit,
			"loyalty_fen":          quote.LoyaltyFen,
			"payable_fen":          quote.PayableFen,
			"cash_fen":             quote.CashFen,
			"updated_at":           time.Now(),
		}).Error
}

func (s *Store) Create(ctx context.Context, requestID, idempotencyKey, hash string, userID, poolID int64, mode, count int32, amount int64, method int32, userCouponID int64, useLoyaltyOffset bool, eligibilityFactsJSON, riskInputJSON, engineSeed string, expireAt time.Time) (*Order, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	order := &Order{
		TenantID:             tenant,
		RequestID:            requestID,
		IdempotencyKey:       idempotencyKey,
		RequestHash:          hash,
		UserID:               userID,
		PoolID:               poolID,
		Mode:                 mode,
		Count:                count,
		AmountFen:            amount,
		UserCouponID:         userCouponID,
		UseLoyaltyOffset:     useLoyaltyOffset,
		EligibilityFactsJSON: eligibilityFactsJSON,
		RiskInputJSON:        riskInputJSON,
		PaymentMethod:        method,
		PaymentStatus:        PaymentStatusUnpaid,
		OrderStatus:          OrderStatusCreated,
		EngineSeed:           engineSeed,
		ExpireAt:             expireAt,
	}
	if err := s.db.WithContext(ctx).Create(order).Error; err != nil {
		return nil, err
	}
	return order, nil
}

// Update 是兼容旧调用方的状态更新入口；现在统一校验订单状态迁移，
// 并通过 order_status 条件更新防止并发请求互相覆盖。
func (s *Store) Update(ctx context.Context, requestID string, amount int64, paymentStatus, orderStatus int32, paymentID string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current int32
		res := tx.Model(&Order{}).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Select("order_status").
			Where("tenant_id = ? AND request_id = ?", tenant, requestID).
			Scan(&current)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if !CanTransitionOrder(current, orderStatus) {
			return ErrInvalidTransition
		}
		updated := tx.Model(&Order{}).
			Where("tenant_id = ? AND request_id = ? AND order_status = ?", tenant, requestID, current).
			Updates(map[string]any{
				"amount_fen":     amount,
				"payment_status": paymentStatus,
				"order_status":   orderStatus,
				"payment_id":     paymentID,
				"updated_at":     time.Now(),
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrConflict
		}
		return nil
	})
}

// MarkPaying 只在订单还没进入 PAYING 时更新，避免支付回调已经把订单推进到 GRANTED 后被降级。
func (s *Store) MarkPaying(ctx context.Context, requestID string, amount int64, paymentID string) (bool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return false, err
	}
	res := s.db.WithContext(ctx).Model(&Order{}).
		Where("tenant_id = ? AND request_id = ? AND order_status IN (?, ?)",
			tenant, requestID, OrderStatusCreated, OrderStatusReserved).
		Updates(map[string]any{
			"amount_fen":     amount,
			"payment_status": PaymentStatusPaying,
			"order_status":   OrderStatusPaying,
			"payment_id":     paymentID,
			"updated_at":     time.Now(),
		})
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected == 1, nil
}

func (s *Store) Grant(ctx context.Context, requestID string, amount int64, from int32) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	if !CanTransitionOrder(from, OrderStatusGranted) {
		return ErrInvalidTransition
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updated := tx.Model(&Order{}).
			Where("tenant_id = ? AND request_id = ? AND order_status = ?", tenant, requestID, from).
			Updates(map[string]any{
				"amount_fen":     amount,
				"payment_status": PaymentStatusPaid,
				"order_status":   OrderStatusGranted,
				"updated_at":     time.Now(),
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrConflict
		}
		return tx.Create(&OrderStateLog{
			TenantID:   tenant,
			RequestID:  requestID,
			FromStatus: from,
			ToStatus:   OrderStatusGranted,
			Reason:     "wallet purchase granted",
			Operator:   "trade-rpc",
		}).Error
	})
}

func (s *Store) Fail(ctx context.Context, requestID string, amount int64, from int32, reason string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	if !CanTransitionOrder(from, OrderStatusFailed) {
		return ErrInvalidTransition
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		updated := tx.Model(&Order{}).
			Where("tenant_id = ? AND request_id = ? AND order_status = ?", tenant, requestID, from).
			Updates(map[string]any{
				"amount_fen":     amount,
				"payment_status": PaymentStatusUnpaid,
				"order_status":   OrderStatusFailed,
				"updated_at":     time.Now(),
			})
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrConflict
		}
		return tx.Create(&OrderStateLog{
			TenantID:   tenant,
			RequestID:  requestID,
			FromStatus: from,
			ToStatus:   OrderStatusFailed,
			Reason:     reason,
			Operator:   "trade-rpc",
		}).Error
	})
}

func (s *Store) AddLog(ctx context.Context, requestID string, from, to int32, reason string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Create(&OrderStateLog{
		TenantID:   tenant,
		RequestID:  requestID,
		FromStatus: from,
		ToStatus:   to,
		Reason:     reason,
		Operator:   "trade-rpc",
	}).Error
}
