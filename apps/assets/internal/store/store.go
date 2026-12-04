package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"lucky/pkg/utils/kafka"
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
		walletKind = WalletKindCash
	}
	if existing, err := s.loadHold(ctx, s.db, tenant, requestID); err == nil {
		if existing.UserID != userID || existing.WalletKind != walletKind || existing.AmountFen != amount {
			return nil, ErrConflict
		}
		if existing.Status != HoldStatusHeld && existing.Status != HoldStatusCaptured {
			return nil, ErrConflict
		}
		w, _ := s.GetWallet(ctx, userID, walletKind)
		return &HoldResult{RequestID: requestID, Status: existing.Status, AvailableFen: w.AvailableFen, HeldFen: w.HeldFen}, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, err
	}

	var result *HoldResult
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// 先在唯一键上占住 request_id，只有真正插入成功的事务才扣钱包。
		// 并发重复请求会命中 ON DUPLICATE KEY，不重复扣款，直接读回已有 Hold。
		ins := tx.Exec(`INSERT INTO wallet_holds
			(tenant_id, request_id, user_id, wallet_kind, amount_fen, status, biz_type, biz_id, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
			ON DUPLICATE KEY UPDATE id=id`,
			tenant, requestID, userID, walletKind, amount, HoldStatusHeld, bizType, bizID)
		if ins.Error != nil {
			return ins.Error
		}
		if ins.RowsAffected == 0 {
			existing, err := s.loadHold(ctx, tx, tenant, requestID)
			if err != nil {
				return err
			}
			if existing.UserID != userID || existing.WalletKind != walletKind || existing.AmountFen != amount {
				return ErrConflict
			}
			if existing.Status != HoldStatusHeld && existing.Status != HoldStatusCaptured {
				return ErrConflict
			}
			var acc struct {
				Available int64 `gorm:"column:available"`
				Held      int64 `gorm:"column:held"`
			}
			if err := tx.Raw(`SELECT available, held FROM wallet_accounts
				WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
				tenant, userID, walletKind).Scan(&acc).Error; err != nil {
				return err
			}
			result = &HoldResult{RequestID: requestID, Status: existing.Status, AvailableFen: acc.Available, HeldFen: acc.Held}
			return nil
		}

		var acc struct {
			Available int64 `gorm:"column:available"`
			Held      int64 `gorm:"column:held"`
		}
		// 单条条件 UPDATE 同时完成“校验余额 + 扣减 + 冻结”，避免先 SELECT FOR UPDATE
		// 再 UPDATE 造成两倍锁持有时间。单用户高并发时只有这一条语句排队。
		upd := tx.Exec(`UPDATE wallet_accounts
			SET available=available-?, held=held+?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND user_id=? AND wallet_kind=? AND available >= ?`,
			amount, amount, tenant, userID, walletKind, amount)
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected == 0 {
			return ErrInsufficient
		}
		if err := tx.Raw(`SELECT available, held FROM wallet_accounts
			WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
			tenant, userID, walletKind).Scan(&acc).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO wallet_ledgers
			(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
			tenant, "h:"+requestID, requestID, userID, walletKind, -amount, LedgerDirectionHold, acc.Available, bizType, bizID).Error; err != nil {
			return err
		}
		if err := saveOutbox(ctx, tx, tenant, "wallet.hold:"+requestID, requestID, "wallet.hold", map[string]any{
			"userId": userID, "walletKind": walletKind, "amountFen": amount,
		}); err != nil {
			return err
		}
		result = &HoldResult{RequestID: requestID, Status: HoldStatusHeld, AvailableFen: acc.Available, HeldFen: acc.Held}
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
		case HoldStatusReleased:
			return nil
		case HoldStatusCaptured:
			return ErrConflict
		}
		if err := tx.Exec(`UPDATE wallet_accounts SET available=available+?, held=held-?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND user_id=? AND wallet_kind=? AND held>=?`,
			h.AmountFen, h.AmountFen, tenant, h.UserID, h.WalletKind, h.AmountFen).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE wallet_holds SET status=?, updated_at=NOW() WHERE tenant_id=? AND id=?`,
			HoldStatusReleased, tenant, h.ID).Error; err != nil {
			return err
		}
		var available int64
		_ = tx.Raw(`SELECT available FROM wallet_accounts WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
			tenant, h.UserID, h.WalletKind).Scan(&available).Error
		if err := tx.Exec(`INSERT INTO wallet_ledgers
			(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'release', ?, NOW())`,
			tenant, "r:"+requestID, requestID, h.UserID, h.WalletKind, h.AmountFen, LedgerDirectionRelease, available, reason).Error; err != nil {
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
		if h.Status == HoldStatusCaptured {
			return nil
		}
		if h.Status != HoldStatusHeld {
			return ErrConflict
		}
		// 条件更新确保只有一个并发 Capture 能推进状态；后到者直接按已捕获返回。
		upd := tx.Exec(`UPDATE wallet_holds SET status=?, updated_at=NOW()
			WHERE tenant_id=? AND id=? AND status=?`, HoldStatusCaptured, tenant, h.ID, HoldStatusHeld)
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected == 0 {
			var status int32
			if err := tx.Raw(`SELECT status FROM wallet_holds WHERE tenant_id=? AND id=?`, tenant, h.ID).Scan(&status).Error; err != nil {
				return err
			}
			if status == HoldStatusCaptured {
				return nil
			}
			return ErrConflict
		}
		held := tx.Exec(`UPDATE wallet_accounts SET held=held-?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND user_id=? AND wallet_kind=? AND held>=?`,
			h.AmountFen, tenant, h.UserID, h.WalletKind, h.AmountFen)
		if held.Error != nil {
			return held.Error
		}
		if held.RowsAffected == 0 {
			return ErrConflict
		}
		var available int64
		_ = tx.Raw(`SELECT available FROM wallet_accounts WHERE tenant_id=? AND user_id=? AND wallet_kind=?`,
			tenant, h.UserID, h.WalletKind).Scan(&available).Error
		if err := tx.Exec(`INSERT INTO wallet_ledgers
			(tenant_id, ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at)
			VALUES (?, ?, ?, ?, ?, 0, ?, ?, 'capture', ?, NOW())
			ON DUPLICATE KEY UPDATE ledger_no=ledger_no`,
			tenant, "c:"+requestID, requestID, h.UserID, h.WalletKind, LedgerDirectionCapture, available, paymentID).Error; err != nil {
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
		walletKind = WalletKindCash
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
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
			tenant, "cr:"+requestID, requestID, userID, walletKind, amount, LedgerDirectionCredit, available, bizType, bizID).Error; err != nil {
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
		VALUES (?, ?, ?, ?, ?, ?, 0, NOW(), '', NOW(), NOW())
		ON DUPLICATE KEY UPDATE id=id`,
		tenant, key, aggregateID, eventType, string(b), kafka.OutboxStatusPending).Error
}
