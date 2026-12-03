package store

import (
	"context"
	"errors"
	"time"

	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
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
	ID            int64     `gorm:"column:id"`
	RequestID     string    `gorm:"column:request_id"`
	RequestHash   string    `gorm:"column:request_hash"`
	UserID        int64     `gorm:"column:user_id"`
	PoolID        int64     `gorm:"column:pool_id"`
	Mode          int32     `gorm:"column:mode"`
	Count         int32     `gorm:"column:count"`
	AmountFen     int64     `gorm:"column:amount_fen"`
	PaymentMethod int32     `gorm:"column:payment_method"`
	PaymentStatus int32     `gorm:"column:payment_status"`
	OrderStatus   int32     `gorm:"column:order_status"`
	PaymentID     string    `gorm:"column:payment_id"`
	EngineSeed    string    `gorm:"column:engine_seed"`
	ExpireAt      time.Time `gorm:"column:expire_at"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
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
	var o Order
	res := s.db.WithContext(ctx).Raw(`SELECT id, request_id, request_hash, user_id, pool_id, mode, count,
		amount_fen, payment_method, payment_status, order_status, payment_id, engine_seed, expire_at, created_at, updated_at
		FROM orders WHERE tenant_id=? AND request_id=?`, tenant, requestID).Scan(&o)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &o, nil
}

func (s *Store) Create(ctx context.Context, requestID, hash string, userID, poolID int64, mode, count int32, amount int64, method int32, engineSeed string, expireAt time.Time) (*Order, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Exec(`INSERT INTO orders
		(tenant_id, request_id, request_hash, user_id, pool_id, mode, count, amount_fen,
		 payment_method, payment_status, order_status, payment_id, engine_seed, expire_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, 0, 0, '', ?, ?, NOW(), NOW())`,
		tenant, requestID, hash, userID, poolID, mode, count, amount, method, engineSeed, expireAt).Error; err != nil {
		return nil, err
	}
	return s.Get(ctx, requestID)
}

func (s *Store) Update(ctx context.Context, requestID string, amount int64, paymentStatus, orderStatus int32, paymentID string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Exec(`UPDATE orders SET amount_fen=?, payment_status=?, order_status=?,
		payment_id=?, updated_at=NOW() WHERE tenant_id=? AND request_id=?`,
		amount, paymentStatus, orderStatus, paymentID, tenant, requestID).Error
}

// MarkPaying 只在订单还没进入 PAYING 时更新，避免支付回调已经把订单推进到 GRANTED 后被降级。
func (s *Store) MarkPaying(ctx context.Context, requestID string, amount int64, paymentID string) (bool, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return false, err
	}
	res := s.db.WithContext(ctx).Exec(`UPDATE orders SET amount_fen=?, payment_status=1, order_status=2,
		payment_id=?, updated_at=NOW()
		WHERE tenant_id=? AND request_id=? AND order_status < 2`,
		amount, paymentID, tenant, requestID)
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
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE orders SET amount_fen=?, payment_status=2, order_status=5, updated_at=NOW()
			WHERE tenant_id=? AND request_id=?`, amount, tenant, requestID).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO order_state_logs
			(tenant_id, request_id, from_status, to_status, reason, operator, created_at)
			VALUES (?, ?, ?, 5, 'wallet purchase granted', 'trade-rpc', NOW())`,
			tenant, requestID, from).Error
	})
}

func (s *Store) Fail(ctx context.Context, requestID string, amount int64, from int32, reason string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE orders SET amount_fen=?, payment_status=0, order_status=9, updated_at=NOW()
			WHERE tenant_id=? AND request_id=?`, amount, tenant, requestID).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO order_state_logs
			(tenant_id, request_id, from_status, to_status, reason, operator, created_at)
			VALUES (?, ?, ?, 9, ?, 'trade-rpc', NOW())`,
			tenant, requestID, from, reason).Error
	})
}

func (s *Store) AddLog(ctx context.Context, requestID string, from, to int32, reason string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Exec(`INSERT INTO order_state_logs
		(tenant_id, request_id, from_status, to_status, reason, operator, created_at)
		VALUES (?, ?, ?, ?, ?, 'trade-rpc', NOW())`,
		tenant, requestID, from, to, reason).Error
}
