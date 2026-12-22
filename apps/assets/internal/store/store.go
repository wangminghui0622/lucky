package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"

	"lucky/pkg/utils/kafka"
	"lucky/pkg/utils/kernel"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrInsufficient    = errors.New("insufficient balance")
	ErrConflict        = errors.New("conflict")
	ErrInvalid         = errors.New("invalid")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type Store struct {
	db     *gorm.DB
	kernel *kernel.GormStore
}

func New(db *gorm.DB) *Store {
	registry := kernel.NewRegistry()
	registry.MustRegister(newAssetDecider(WalletHoldAggregateType, WalletHoldMachine, HoldStatusHeld))
	registry.MustRegister(newAssetDecider(PaymentOrderAggregateType, PaymentOrderMachine, PaymentOrderCreated))
	return &Store{db: db, kernel: kernel.NewGormStore(db, registry)}
}

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, ErrUnauthenticated
	}
	return id, nil
}

type Wallet struct {
	UserID       int64  `gorm:"column:user_id"`
	WalletKind   int32  `gorm:"column:wallet_kind"`
	Currency     string `gorm:"column:currency"`
	AvailableFen int64  `gorm:"column:available_fen"`
	HeldFen      int64  `gorm:"column:held_fen"`
	Version      int64  `gorm:"column:version"`
}

type HoldResult struct {
	RequestID    string
	Status       int32
	AvailableFen int64
	HeldFen      int64
}

type holdRow struct {
	ID         int64 `gorm:"column:id"`
	UserID     int64 `gorm:"column:user_id"`
	WalletKind int32 `gorm:"column:wallet_kind"`
	AmountFen  int64 `gorm:"column:amount_fen"`
	Status     int32 `gorm:"column:status"`
}

func (s *Store) GetWallet(ctx context.Context, userID int64, walletKind int32) (*Wallet, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var w Wallet
	res := s.db.WithContext(ctx).Table("wallet_accounts").
		Select("user_id, wallet_kind, currency, available AS available_fen, held AS held_fen, version").
		Where("tenant_id = ? AND user_id = ? AND wallet_kind = ?", tenant, userID, walletKind).
		Limit(1).
		Find(&w)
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
	err = s.transactionWithNotify(ctx, func(tx *gorm.DB) error {
		// 先在唯一键上占住 request_id，只有真正插入成功的事务才扣钱包。
		// 并发重复请求会命中 ON DUPLICATE KEY，不重复扣款，直接读回已有 Hold。
		ins := tx.WithContext(ctx).Table("wallet_holds").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"id": gorm.Expr("id")})}).
			Create(map[string]any{
				"tenant_id": tenant, "request_id": requestID, "user_id": userID, "wallet_kind": walletKind,
				"amount_fen": amount, "status": HoldStatusHeld, "biz_type": bizType, "biz_id": bizID,
				"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
			})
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
			if err := tx.WithContext(ctx).Table("wallet_accounts").
				Select("available, held").
				Where("tenant_id = ? AND user_id = ? AND wallet_kind = ?", tenant, userID, walletKind).
				Find(&acc).Error; err != nil {
				return err
			}
			result = &HoldResult{RequestID: requestID, Status: existing.Status, AvailableFen: acc.Available, HeldFen: acc.Held}
			return nil
		}
		if err := s.kernel.EnsureTx(ctx, tx,
			s.assetRef(tenant, WalletHoldAggregateType, requestID), HoldStatusHeld,
			holdBlob(requestID, userID, walletKind, amount, HoldStatusHeld)); err != nil {
			return err
		}

		var acc struct {
			Available int64 `gorm:"column:available"`
			Held      int64 `gorm:"column:held"`
		}
		// 单条条件 UPDATE 同时完成“校验余额 + 扣减 + 冻结”，避免先 SELECT FOR UPDATE
		// 再 UPDATE 造成两倍锁持有时间。单用户高并发时只有这一条语句排队。
		upd := tx.WithContext(ctx).Table("wallet_accounts").
			Where("tenant_id = ? AND user_id = ? AND wallet_kind = ? AND available >= ?", tenant, userID, walletKind, amount).
			Updates(map[string]any{
				"available":  gorm.Expr("available - ?", amount),
				"held":       gorm.Expr("held + ?", amount),
				"version":    gorm.Expr("version + 1"),
				"updated_at": gorm.Expr("NOW()"),
			})
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected == 0 {
			return ErrInsufficient
		}
		if err := tx.WithContext(ctx).Table("wallet_accounts").
			Select("available, held").
			Where("tenant_id = ? AND user_id = ? AND wallet_kind = ?", tenant, userID, walletKind).
			Find(&acc).Error; err != nil {
			return err
		}
		if err := insertLedger(ctx, tx, tenant, "h:"+requestID, requestID, userID, walletKind, -amount, LedgerDirectionHold, acc.Available, bizType, bizID); err != nil {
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
	return s.transactionWithNotify(ctx, func(tx *gorm.DB) error {
		h, err := lockHold(ctx, tx, tenant, requestID)
		if err != nil {
			return err
		}
		switch h.Status {
		case HoldStatusReleased:
			return nil
		case HoldStatusCaptured:
			return ErrConflict
		}
		if err := tx.WithContext(ctx).Table("wallet_accounts").
			Where("tenant_id = ? AND user_id = ? AND wallet_kind = ? AND held >= ?", tenant, h.UserID, h.WalletKind, h.AmountFen).
			Updates(map[string]any{
				"available":  gorm.Expr("available + ?", h.AmountFen),
				"held":       gorm.Expr("held - ?", h.AmountFen),
				"version":    gorm.Expr("version + 1"),
				"updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
		if err := s.applyAssetTransition(ctx, tx,
			s.assetRef(tenant, WalletHoldAggregateType, requestID), h.Status, HoldStatusReleased,
			holdBlob(requestID, h.UserID, h.WalletKind, h.AmountFen, HoldStatusReleased), reason, "assets"); err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Table("wallet_holds").
			Where("tenant_id = ? AND id = ?", tenant, h.ID).
			Updates(map[string]any{"status": HoldStatusReleased, "updated_at": gorm.Expr("NOW()")}).Error; err != nil {
			return err
		}
		available := walletAvailable(ctx, tx, tenant, h.UserID, h.WalletKind)
		if err := insertLedger(ctx, tx, tenant, "r:"+requestID, requestID, h.UserID, h.WalletKind, h.AmountFen, LedgerDirectionRelease, available, "release", reason); err != nil {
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
	return s.transactionWithNotify(ctx, func(tx *gorm.DB) error {
		h, err := lockHold(ctx, tx, tenant, requestID)
		if err != nil {
			return err
		}
		if h.Status == HoldStatusCaptured {
			return nil
		}
		if h.Status != HoldStatusHeld {
			return ErrConflict
		}
		// 条件更新确保只有一个并发 Capture 能推进状态；后到者直接按已捕获返回。
		upd := tx.WithContext(ctx).Table("wallet_holds").
			Where("tenant_id = ? AND id = ? AND status = ?", tenant, h.ID, HoldStatusHeld).
			Updates(map[string]any{"status": HoldStatusCaptured, "updated_at": gorm.Expr("NOW()")})
		if upd.Error != nil {
			return upd.Error
		}
		if upd.RowsAffected == 0 {
			var status int32
			if err := tx.WithContext(ctx).Table("wallet_holds").
				Select("status").
				Where("tenant_id = ? AND id = ?", tenant, h.ID).
				Scan(&status).Error; err != nil {
				return err
			}
			if status == HoldStatusCaptured {
				return nil
			}
			return ErrConflict
		}
		held := tx.WithContext(ctx).Table("wallet_accounts").
			Where("tenant_id = ? AND user_id = ? AND wallet_kind = ? AND held >= ?", tenant, h.UserID, h.WalletKind, h.AmountFen).
			Updates(map[string]any{
				"held":       gorm.Expr("held - ?", h.AmountFen),
				"version":    gorm.Expr("version + 1"),
				"updated_at": gorm.Expr("NOW()"),
			})
		if held.Error != nil {
			return held.Error
		}
		if held.RowsAffected == 0 {
			return ErrConflict
		}
		if err := s.applyAssetTransition(ctx, tx,
			s.assetRef(tenant, WalletHoldAggregateType, requestID), HoldStatusHeld, HoldStatusCaptured,
			holdBlob(requestID, h.UserID, h.WalletKind, h.AmountFen, HoldStatusCaptured), "capture", "assets"); err != nil {
			return err
		}
		available := walletAvailable(ctx, tx, tenant, h.UserID, h.WalletKind)
		if err := insertLedgerCapture(ctx, tx, tenant, "c:"+requestID, requestID, h.UserID, h.WalletKind, available, paymentID); err != nil {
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
	ledgerNo := "cr:" + requestID
	var existed struct {
		UserID     int64 `gorm:"column:user_id"`
		WalletKind int32 `gorm:"column:wallet_kind"`
		AmountFen  int64 `gorm:"column:amount_fen"`
		Direction  int32 `gorm:"column:direction"`
	}
	checkCredit := func(db *gorm.DB) (bool, error) {
		check := db.WithContext(ctx).Table("wallet_ledgers").
			Select("user_id, wallet_kind, amount_fen, direction").
			Where("tenant_id = ? AND ledger_no = ?", tenant, ledgerNo).
			Limit(1).Find(&existed)
		if check.Error != nil {
			return false, check.Error
		}
		if check.RowsAffected == 0 {
			return false, nil
		}
		if existed.UserID != userID || existed.WalletKind != walletKind ||
			existed.AmountFen != amount || existed.Direction != LedgerDirectionCredit {
			return false, ErrConflict
		}
		return true, nil
	}
	err = s.transactionWithNotify(ctx, func(tx *gorm.DB) error {
		// Credit 可能因下游重试被重复调用；先按 ledger_no 判重。
		// 如果同一 request_id 已经入账且金额/用户/钱包一致，直接返回成功，
		// 避免再次增加余额后撞唯一键，让调用方误判为失败。
		if found, err := checkCredit(tx); err != nil {
			return err
		} else if found {
			return nil
		}

		res := tx.WithContext(ctx).Table("wallet_accounts").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
				"available":  gorm.Expr("available + ?", amount),
				"version":    gorm.Expr("version + 1"),
				"updated_at": gorm.Expr("NOW()"),
			})}).
			Create(map[string]any{
				"tenant_id": tenant, "user_id": userID, "wallet_kind": walletKind, "currency": "CNY",
				"available": amount, "held": 0, "version": 1,
				"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
			})
		if res.Error != nil {
			return res.Error
		}
		available := walletAvailable(ctx, tx, tenant, userID, walletKind)
		if err := insertLedger(ctx, tx, tenant, "cr:"+requestID, requestID, userID, walletKind, amount, LedgerDirectionCredit, available, bizType, bizID); err != nil {
			return err
		}
		return saveOutbox(ctx, tx, tenant, "wallet.credit:"+requestID, requestID, "wallet.credit", map[string]any{
			"userId": userID, "walletKind": walletKind, "amountFen": amount,
		})
	})
	if err != nil {
		// A concurrent callback/poll may have committed the same credit while
		// this transaction lost the unique-key race. Verify the committed row
		// before returning an error so the caller stays idempotent.
		if found, checkErr := checkCredit(s.db); checkErr == nil && found {
			return nil
		}
		return err
	}
	return nil
}

func (s *Store) loadHold(ctx context.Context, tx *gorm.DB, tenant int64, requestID string) (*holdRow, error) {
	var h holdRow
	res := tx.WithContext(ctx).Table("wallet_holds").
		Select("id, user_id, wallet_kind, amount_fen, status").
		Where("tenant_id = ? AND request_id = ?", tenant, requestID).
		Limit(1).
		Find(&h)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &h, nil
}

func lockHold(ctx context.Context, tx *gorm.DB, tenant int64, requestID string) (*holdRow, error) {
	var h holdRow
	res := tx.WithContext(ctx).Table("wallet_holds").
		Clauses(clause.Locking{Strength: "UPDATE"}).
		Select("id, user_id, wallet_kind, amount_fen, status").
		Where("tenant_id = ? AND request_id = ?", tenant, requestID).
		Limit(1).
		Find(&h)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &h, nil
}

func walletAvailable(ctx context.Context, tx *gorm.DB, tenant, userID int64, walletKind int32) int64 {
	var available int64
	_ = tx.WithContext(ctx).Table("wallet_accounts").
		Select("available").
		Where("tenant_id = ? AND user_id = ? AND wallet_kind = ?", tenant, userID, walletKind).
		Scan(&available).Error
	return available
}

func insertLedger(ctx context.Context, tx *gorm.DB, tenant int64, ledgerNo, requestID string, userID int64, walletKind int32, amountFen int64, direction int32, balanceAfter int64, bizType, bizID string) error {
	return tx.WithContext(ctx).Table("wallet_ledgers").Create(map[string]any{
		"tenant_id": tenant, "ledger_no": ledgerNo, "request_id": requestID, "user_id": userID,
		"wallet_kind": walletKind, "amount_fen": amountFen, "direction": direction,
		"balance_after": balanceAfter, "biz_type": bizType, "biz_id": bizID,
		"created_at": gorm.Expr("NOW()"),
	}).Error
}

func insertLedgerCapture(ctx context.Context, tx *gorm.DB, tenant int64, ledgerNo, requestID string, userID int64, walletKind int32, balanceAfter int64, paymentID string) error {
	return tx.WithContext(ctx).Table("wallet_ledgers").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"id": gorm.Expr("id")})}).
		Create(map[string]any{
			"tenant_id": tenant, "ledger_no": ledgerNo, "request_id": requestID, "user_id": userID,
			"wallet_kind": walletKind, "amount_fen": 0, "direction": LedgerDirectionCapture,
			"balance_after": balanceAfter, "biz_type": "capture", "biz_id": paymentID,
			"created_at": gorm.Expr("NOW()"),
		}).Error
}

func notifyOutbox() {
	kafka.NotifyOutbox("outbox_events")
	kafka.NotifyOutbox(kafka.OutboxNotifyKernelEffects)
}

func (s *Store) transactionWithNotify(ctx context.Context, fn func(tx *gorm.DB) error) error {
	err := s.db.WithContext(ctx).Transaction(fn)
	if err == nil {
		notifyOutbox()
	}
	return err
}

func saveOutbox(ctx context.Context, tx *gorm.DB, tenant int64, key, aggregateID, eventType string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	// assets 发件箱统一写入 kernel_effects，Kafka 只做最终传输。
	return kernel.EnqueueOutboxTx(ctx, tx, tenant, "assets", key, aggregateID, eventType, b)
}
