package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrInsufficient    = errors.New("insufficient balance")
	ErrConflict        = errors.New("conflict")
	ErrInvalid         = errors.New("invalid")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, ErrUnauthenticated
	}
	return id, nil
}

type Wallet struct {
	UserID       int64
	WalletKind   int32
	Currency     string
	AvailableFen int64
	HeldFen      int64
	Version      int64
}

type HoldResult struct {
	RequestID    string
	Status       int32
	AvailableFen int64
	HeldFen      int64
}

func (s *Store) GetWallet(ctx context.Context, userID int64, walletKind int32) (*Wallet, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var w Wallet
	res := s.db.WithContext(ctx).Raw(`SELECT user_id, wallet_kind, currency,
		available AS available_fen, held AS held_fen, version
		FROM wallet_accounts WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
		tenant, userID, walletKind).Scan(&w)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return &Wallet{UserID: userID, WalletKind: walletKind, Currency: "CNY"}, nil
	}
	return &w, nil
}

func (s *Store) Hold(ctx context.Context, requestID string, userID int64, walletKind int32, amount int64, bizType, bizID string) (*HoldResult, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" || userID <= 0 || amount <= 0 {
		return nil, fmt.Errorf("%w: request_id/user_id/amount required", ErrInvalid)
	}
	if walletKind == 0 {
		walletKind = 1
	}
	if existing, err := s.loadHold(ctx, s.db, tenant, requestID); err == nil {
		if existing.UserID != userID || existing.WalletKind != walletKind || existing.AmountFen != amount {
			return nil, ErrConflict
		}
		if existing.Status != 1 && existing.Status != 2 {
			return nil, ErrConflict
		}
		w, _ := s.GetWallet(ctx, userID, walletKind)
		return &HoldResult{RequestID: requestID, Status: existing.Status, AvailableFen: w.AvailableFen, HeldFen: w.HeldFen}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	var result *HoldResult
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var acc struct {
			Available int64 `gorm:"column:available"`
			Held      int64 `gorm:"column:held"`
		}
		res := tx.Raw(`SELECT available, held FROM wallet_accounts
			WHERE tenant_id=? AND user_id=? AND wallet_kind=? FOR UPDATE`,
			tenant, userID, walletKind).Scan(&acc)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 || acc.Available < amount {
			return ErrInsufficient
		}
		if err := tx.Exec(`UPDATE wallet_accounts SET available=available-?, held=held+?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
			amount, amount, tenant, userID, walletKind).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO wallet_holds
			(tenant_id, request_id, user_id, wallet_kind, amount_fen, status, biz_type, biz_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 1, ?, ?, NOW(), NOW())`,
			tenant, requestID, userID, walletKind, amount, bizType, bizID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO wallet_ledgers
			(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 3, ?, ?, ?, NOW())`,
			tenant, "h:"+requestID, requestID, userID, walletKind, -amount, acc.Available-amount, bizType, bizID).Error; err != nil {
			return err
		}
		if err := saveOutbox(ctx, tx, tenant, "wallet.hold:"+requestID, requestID, "wallet.hold", map[string]any{
			"userId": userID, "walletKind": walletKind, "amountFen": amount,
		}); err != nil {
			return err
		}
		result = &HoldResult{RequestID: requestID, Status: 1, AvailableFen: acc.Available - amount, HeldFen: acc.Held + amount}
		return nil
	})
	if err != nil {
		if existing, e := s.loadHold(ctx, s.db, tenant, requestID); e == nil {
			w, _ := s.GetWallet(ctx, userID, walletKind)
			return &HoldResult{RequestID: requestID, Status: existing.Status, AvailableFen: w.AvailableFen, HeldFen: w.HeldFen}, nil
		}
		return nil, err
	}
	return result, nil
}

func (s *Store) ReleaseHold(ctx context.Context, requestID, reason string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var h struct {
			ID         int64 `gorm:"column:id"`
			UserID     int64 `gorm:"column:user_id"`
			WalletKind int32 `gorm:"column:wallet_kind"`
			AmountFen  int64 `gorm:"column:amount_fen"`
			Status     int32 `gorm:"column:status"`
		}
		res := tx.Raw(`SELECT id, user_id, wallet_kind, amount_fen, status FROM wallet_holds
			WHERE tenant_id=? AND request_id=? FOR UPDATE`, tenant, requestID).Scan(&h)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		switch h.Status {
		case 3:
			return nil
		case 2:
			return ErrConflict
		}
		if err := tx.Exec(`UPDATE wallet_accounts SET available=available+?, held=held-?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND user_id=? AND wallet_kind=? AND held>=?`,
			h.AmountFen, h.AmountFen, tenant, h.UserID, h.WalletKind, h.AmountFen).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE wallet_holds SET status=3, updated_at=NOW() WHERE tenant_id=? AND id=?`, tenant, h.ID).Error; err != nil {
			return err
		}
		var available int64
		_ = tx.Raw(`SELECT available FROM wallet_accounts WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
			tenant, h.UserID, h.WalletKind).Scan(&available).Error
		if err := tx.Exec(`INSERT INTO wallet_ledgers
			(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 4, ?, 'release', ?, NOW())`,
			tenant, "r:"+requestID, requestID, h.UserID, h.WalletKind, h.AmountFen, available, reason).Error; err != nil {
			return err
		}
		return saveOutbox(ctx, tx, tenant, "wallet.release:"+requestID, requestID, "wallet.release", map[string]any{
			"userId": h.UserID, "walletKind": h.WalletKind, "amountFen": h.AmountFen,
		})
	})
}

func (s *Store) CaptureHold(ctx context.Context, requestID, paymentID string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var h struct {
			ID         int64 `gorm:"column:id"`
			UserID     int64 `gorm:"column:user_id"`
			WalletKind int32 `gorm:"column:wallet_kind"`
			AmountFen  int64 `gorm:"column:amount_fen"`
			Status     int32 `gorm:"column:status"`
		}
		res := tx.Raw(`SELECT id, user_id, wallet_kind, amount_fen, status FROM wallet_holds
			WHERE tenant_id=? AND request_id=? FOR UPDATE`, tenant, requestID).Scan(&h)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if h.Status == 2 {
			return nil
		}
		if h.Status != 1 {
			return ErrConflict
		}
		if err := tx.Exec(`UPDATE wallet_accounts SET held=held-?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND user_id=? AND wallet_kind=? AND held>=?`,
			h.AmountFen, tenant, h.UserID, h.WalletKind, h.AmountFen).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE wallet_holds SET status=2, updated_at=NOW() WHERE tenant_id=? AND id=?`, tenant, h.ID).Error; err != nil {
			return err
		}
		var available int64
		_ = tx.Raw(`SELECT available FROM wallet_accounts WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
			tenant, h.UserID, h.WalletKind).Scan(&available).Error
		if err := tx.Exec(`INSERT INTO wallet_ledgers
			(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
			VALUES (?, ?, ?, ?, ?, 0, 5, ?, 'capture', ?, NOW())`,
			tenant, "c:"+requestID, requestID, h.UserID, h.WalletKind, available, paymentID).Error; err != nil {
			return err
		}
		return saveOutbox(ctx, tx, tenant, "wallet.capture:"+requestID, requestID, "wallet.capture", map[string]any{
			"userId": h.UserID, "walletKind": h.WalletKind, "amountFen": h.AmountFen, "paymentId": paymentID,
		})
	})
}

func (s *Store) Credit(ctx context.Context, requestID string, userID int64, walletKind int32, amount int64, bizType, bizID string) error {
	tenant, err := tenantID(ctx)
	if err != nil {
		return err
	}
	if requestID == "" || userID <= 0 || amount <= 0 {
		return ErrInvalid
	}
	if walletKind == 0 {
		walletKind = 1
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`INSERT INTO wallet_accounts
			(tenant_id, user_id, wallet_kind, currency, available, held, version, created_at, updated_at)
			VALUES (?, ?, ?, 'CNY', ?, 0, 1, NOW(), NOW())
			ON DUPLICATE KEY UPDATE available=available+VALUES(available), version=version+1, updated_at=NOW()`,
			tenant, userID, walletKind, amount)
		if res.Error != nil {
			return res.Error
		}
		var available int64
		_ = tx.Raw(`SELECT available FROM wallet_accounts WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
			tenant, userID, walletKind).Scan(&available).Error
		if err := tx.Exec(`INSERT INTO wallet_ledgers
			(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, ?, ?, ?, NOW())`,
			tenant, "cr:"+requestID, requestID, userID, walletKind, amount, available, bizType, bizID).Error; err != nil {
			return err
		}
		return saveOutbox(ctx, tx, tenant, "wallet.credit:"+requestID, requestID, "wallet.credit", map[string]any{
			"userId": userID, "walletKind": walletKind, "amountFen": amount,
		})
	})
}

func (s *Store) loadHold(ctx context.Context, tx *gorm.DB, tenant int64, requestID string) (*struct {
	UserID     int64
	WalletKind int32
	AmountFen  int64
	Status     int32
}, error) {
	var h struct {
		UserID     int64
		WalletKind int32
		AmountFen  int64
		Status     int32
	}
	res := tx.WithContext(ctx).Raw(`SELECT user_id, wallet_kind, amount_fen, status FROM wallet_holds
		WHERE tenant_id=? AND request_id=?`, tenant, requestID).Scan(&h)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &h, nil
}

func saveOutbox(ctx context.Context, tx *gorm.DB, tenant int64, key, aggregateID, eventType string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Exec(`INSERT INTO outbox_events
		(tenant_id, event_key, aggregate_id, event_type, payload, status, attempts, next_at, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 0, 0, NOW(), '', NOW(), NOW())
		ON DUPLICATE KEY UPDATE id=id`,
		tenant, key, aggregateID, eventType, string(b)).Error
}
