package store

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// 支付对账渠道：1 微信支付 2 支付宝 3 汇付（lucky 当前映射为 bank 渠道）。
const (
	ReconciliationProviderWechat int32 = 1
	ReconciliationProviderAlipay int32 = 2
	ReconciliationProviderHuifu  int32 = 3
)

const (
	SettlementStateMatched     int32 = 1
	SettlementStateDiscrepancy int32 = 2
)

type SettlementLineInput struct {
	LineID          string
	ProviderOrderID string
	GrossMinor      int64
	FeeMinor        int64
	NetMinor        int64
	Currency        string
}

type SettlementLine struct {
	ID                int64     `gorm:"column:id"`
	TenantID          int64     `gorm:"column:tenant_id"`
	Provider          int32     `gorm:"column:provider"`
	MerchantAccountID string    `gorm:"column:merchant_account_id"`
	SettlementDate    time.Time `gorm:"column:settlement_date"`
	LineID            string    `gorm:"column:line_id"`
	ProviderOrderID   string    `gorm:"column:provider_order_id"`
	GrossMinor        int64     `gorm:"column:gross_minor"`
	FeeMinor          int64     `gorm:"column:fee_minor"`
	NetMinor          int64     `gorm:"column:net_minor"`
	Currency          string    `gorm:"column:currency"`
	State             int32     `gorm:"column:state"`
	DiscrepancyCode   string    `gorm:"column:discrepancy_code"`
	OrderID           int64     `gorm:"column:order_id"`
	AttemptID         int64     `gorm:"column:attempt_id"`
	CreatedAt         time.Time `gorm:"column:created_at"`
}

type ReconciliationIssue struct {
	ID                   int64      `gorm:"column:id"`
	TenantID             int64      `gorm:"column:tenant_id"`
	Provider             int32      `gorm:"column:provider"`
	MerchantAccountID    string     `gorm:"column:merchant_account_id"`
	SettlementDate       time.Time  `gorm:"column:settlement_date"`
	IssueType            int32      `gorm:"column:issue_type"`
	ProviderOrderID      string     `gorm:"column:provider_order_id"`
	OrderID              int64      `gorm:"column:order_id"`
	AttemptID            int64      `gorm:"column:attempt_id"`
	ExpectedGrossMinor   int64      `gorm:"column:expected_gross_minor"`
	Currency             string     `gorm:"column:currency"`
	ResolvedSettlementID int64      `gorm:"column:resolved_settlement_id"`
	CreatedAt            time.Time  `gorm:"column:created_at"`
	ResolvedAt           *time.Time `gorm:"column:resolved_at"`
}

type ReconciliationSummary struct {
	LineCount        uint32
	MatchedCount     uint32
	DiscrepancyCount uint32
	OpenMissingCount uint32
	GrossMinor       int64
	FeeMinor         int64
	NetMinor         int64
}

type DailyProviderReconciliation struct {
	Provider          int32
	ProviderName      string
	MerchantAccountID string
	SettlementDate    string
	Summary           ReconciliationSummary
	Lines             []SettlementLine
	Issues            []ReconciliationIssue
}

type RecordSettlementLineResult struct {
	LineID          string
	ProviderOrderID string
	OK              bool
	Error           string
	SettlementID    int64
	OrderID         int64
	AttemptID       int64
	State           string
	DiscrepancyCode string
	Replay          bool
}

type RecordSettlementLinesResult struct {
	SuccessCount uint32
	FailureCount uint32
	Results      []RecordSettlementLineResult
}

type FinalizeProviderReconciliationResult struct {
	Provider                int32
	ProviderName            string
	MerchantAccountID       string
	SettlementDate          string
	PaidFromUnixMillis      int64
	PaidToUnixMillis        int64
	ScannedPaidAttemptCount uint32
	NewIssueCount           uint32
	OpenMissingCount        uint32
}

func reconciliationProviderMeta(provider int32) (name, providerKey string, method int32, ok bool) {
	switch provider {
	case ReconciliationProviderWechat:
		return "微信支付", "wechat", 3, true
	case ReconciliationProviderAlipay:
		return "支付宝", "alipay", 2, true
	case ReconciliationProviderHuifu:
		return "汇付", "bank", 4, true
	default:
		return "", "", 0, false
	}
}

func parseSettlementDate(raw string) (time.Time, string, error) {
	value := strings.TrimSpace(raw)
	parsed, err := time.Parse("2006-01-02", value)
	if err != nil || parsed.Format("2006-01-02") != value {
		return time.Time{}, "", fmt.Errorf("%w: settlement_date must be YYYY-MM-DD", ErrInvalid)
	}
	return parsed.UTC(), value, nil
}

// GetDailyProviderReconciliation 按渠道、商户账户、结算日期查询当日对账汇总、明细和缺失问题。
func (s *Store) GetDailyProviderReconciliation(ctx context.Context, provider int32, merchantAccountID, dateStr string) (*DailyProviderReconciliation, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	providerName, _, _, ok := reconciliationProviderMeta(provider)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported provider", ErrInvalid)
	}
	merchantAccountID = strings.TrimSpace(merchantAccountID)
	if merchantAccountID == "" || len(merchantAccountID) > 64 {
		return nil, fmt.Errorf("%w: invalid merchant_account_id", ErrInvalid)
	}
	date, normalizedDate, err := parseSettlementDate(dateStr)
	if err != nil {
		return nil, err
	}

	out := &DailyProviderReconciliation{
		Provider: provider, ProviderName: providerName,
		MerchantAccountID: merchantAccountID, SettlementDate: normalizedDate,
	}
	if err := s.db.WithContext(ctx).Table("payment_provider_settlement").
		Select("id, tenant_id, provider, merchant_account_id, settlement_date, line_id, provider_order_id, gross_minor, fee_minor, net_minor, currency, state, discrepancy_code, order_id, attempt_id, created_at").
		Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND settlement_date = ?", tenant, provider, merchantAccountID, date).
		Order("id DESC").Limit(500).Scan(&out.Lines).Error; err != nil {
		return nil, err
	}
	if err := s.db.WithContext(ctx).Table("payment_provider_reconciliation_issue").
		Select("id, tenant_id, provider, merchant_account_id, settlement_date, issue_type, provider_order_id, order_id, attempt_id, expected_gross_minor, currency, resolved_settlement_id, created_at, resolved_at").
		Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND settlement_date = ?", tenant, provider, merchantAccountID, date).
		Order("id DESC").Limit(500).Scan(&out.Issues).Error; err != nil {
		return nil, err
	}

	var summary struct {
		LineCount        int64
		MatchedCount     int64
		DiscrepancyCount int64
		GrossMinor       int64
		FeeMinor         int64
		NetMinor         int64
	}
	if err := s.db.WithContext(ctx).Table("payment_provider_settlement").
		Select(`COUNT(*) AS line_count,
			COALESCE(SUM(CASE WHEN state = 1 THEN 1 ELSE 0 END), 0) AS matched_count,
			COALESCE(SUM(CASE WHEN state = 2 THEN 1 ELSE 0 END), 0) AS discrepancy_count,
			COALESCE(SUM(gross_minor), 0) AS gross_minor,
			COALESCE(SUM(fee_minor), 0) AS fee_minor,
			COALESCE(SUM(net_minor), 0) AS net_minor`).
		Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND settlement_date = ?", tenant, provider, merchantAccountID, date).
		Scan(&summary).Error; err != nil {
		return nil, err
	}
	var openMissing int64
	if err := s.db.WithContext(ctx).Table("payment_provider_reconciliation_issue").
		Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND settlement_date = ? AND resolved_at IS NULL", tenant, provider, merchantAccountID, date).
		Count(&openMissing).Error; err != nil {
		return nil, err
	}
	out.Summary = ReconciliationSummary{
		LineCount: uint32(summary.LineCount), MatchedCount: uint32(summary.MatchedCount),
		DiscrepancyCount: uint32(summary.DiscrepancyCount), OpenMissingCount: uint32(openMissing),
		GrossMinor: summary.GrossMinor, FeeMinor: summary.FeeMinor, NetMinor: summary.NetMinor,
	}
	if out.Lines == nil {
		out.Lines = []SettlementLine{}
	}
	if out.Issues == nil {
		out.Issues = []ReconciliationIssue{}
	}
	return out, nil
}

// RecordProviderSettlementLines 录入渠道结算明细，按渠道订单号匹配已支付的支付单并标记差异。
func (s *Store) RecordProviderSettlementLines(ctx context.Context, provider int32, merchantAccountID, dateStr string, inputs []SettlementLineInput) (*RecordSettlementLinesResult, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	_, _, method, ok := reconciliationProviderMeta(provider)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported provider", ErrInvalid)
	}
	merchantAccountID = strings.TrimSpace(merchantAccountID)
	if merchantAccountID == "" || len(merchantAccountID) > 64 {
		return nil, fmt.Errorf("%w: invalid merchant_account_id", ErrInvalid)
	}
	date, _, err := parseSettlementDate(dateStr)
	if err != nil {
		return nil, err
	}
	out := &RecordSettlementLinesResult{Results: make([]RecordSettlementLineResult, 0, len(inputs))}
	for _, input := range inputs {
		result := s.recordProviderSettlementLine(ctx, tenant, provider, method, merchantAccountID, date, input)
		if result.OK {
			out.SuccessCount++
		} else {
			out.FailureCount++
		}
		out.Results = append(out.Results, result)
	}
	return out, nil
}

func (s *Store) recordProviderSettlementLine(ctx context.Context, tenant int64, provider, method int32, merchant string, date time.Time, input SettlementLineInput) RecordSettlementLineResult {
	result := RecordSettlementLineResult{
		LineID: strings.TrimSpace(input.LineID), ProviderOrderID: strings.TrimSpace(input.ProviderOrderID),
	}
	if result.LineID == "" || len(result.LineID) > 128 {
		result.Error = "line_id required and must be <= 128 chars"
		return result
	}
	if result.ProviderOrderID == "" || len(result.ProviderOrderID) > 128 {
		result.Error = "provider_order_id required and must be <= 128 chars"
		return result
	}
	if input.GrossMinor <= 0 || input.FeeMinor < 0 || input.NetMinor < 0 || input.GrossMinor != input.FeeMinor+input.NetMinor {
		result.Error = "gross_minor must be > 0 and equal fee_minor + net_minor"
		return result
	}
	currency := strings.ToUpper(strings.TrimSpace(input.Currency))
	if currency == "" {
		currency = "CNY"
	}
	if len(currency) > 16 {
		result.Error = "invalid currency"
		return result
	}

	var replayLine SettlementLine
	err := s.db.WithContext(ctx).Table("payment_provider_settlement").
		Select("id, line_id, provider_order_id, gross_minor, fee_minor, net_minor, state, discrepancy_code, order_id, attempt_id").
		Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND line_id = ?", tenant, provider, merchant, result.LineID).
		Limit(1).Find(&replayLine).Error
	if err != nil {
		result.Error = "query settlement line failed"
		return result
	}
	if replayLine.ID > 0 {
		if replayLine.ProviderOrderID != result.ProviderOrderID || replayLine.GrossMinor != input.GrossMinor ||
			replayLine.FeeMinor != input.FeeMinor || replayLine.NetMinor != input.NetMinor {
			result.Error = "line_id conflict with different payload"
			return result
		}
		result.OK = true
		result.Replay = true
		result.SettlementID = replayLine.ID
		result.OrderID = replayLine.OrderID
		result.AttemptID = replayLine.AttemptID
		result.State = "DISCREPANCY"
		if replayLine.State == SettlementStateMatched {
			result.State = "MATCHED"
		}
		result.DiscrepancyCode = replayLine.DiscrepancyCode
		return result
	}

	var existingByOrder SettlementLine
	if err := s.db.WithContext(ctx).Table("payment_provider_settlement").
		Select("id, line_id, provider_order_id, state, discrepancy_code, order_id, attempt_id").
		Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND provider_order_id = ?", tenant, provider, merchant, result.ProviderOrderID).
		Limit(1).Find(&existingByOrder).Error; err != nil {
		result.Error = "query settlement by order failed"
		return result
	}
	if existingByOrder.ID > 0 {
		result.Error = "provider_order_id already recorded with another line_id"
		return result
	}

	state := SettlementStateDiscrepancy
	discrepancyCode := "ORDER_NOT_FOUND"
	var orderID, attemptID int64
	var order struct {
		ID        int64
		AmountFen int64
	}
	if err := s.db.WithContext(ctx).Table("payment_orders").
		Select("id, amount_fen").
		Where("tenant_id = ? AND status = ? AND method = ? AND (provider_order_id = ? OR request_id = ?)",
			tenant, PaymentOrderPaid, method, result.ProviderOrderID, result.ProviderOrderID).
		Order("id").Limit(1).Find(&order).Error; err != nil {
		result.Error = "query payment order failed"
		return result
	}
	if order.ID > 0 {
		orderID = order.ID
		attemptID = order.ID
		if order.AmountFen == input.GrossMinor {
			state = SettlementStateMatched
			discrepancyCode = ""
		} else {
			discrepancyCode = "AMOUNT_MISMATCH"
		}
	}

	var lineID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Table("payment_provider_settlement").Create(map[string]any{
			"tenant_id": tenant, "provider": provider, "merchant_account_id": merchant,
			"settlement_date": date, "line_id": result.LineID, "provider_order_id": result.ProviderOrderID,
			"gross_minor": input.GrossMinor, "fee_minor": input.FeeMinor, "net_minor": input.NetMinor,
			"currency": currency, "state": state, "discrepancy_code": discrepancyCode,
			"order_id": orderID, "attempt_id": attemptID,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
			return err
		}
		var created SettlementLine
		if err := tx.Table("payment_provider_settlement").
			Select("id").
			Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND line_id = ?", tenant, provider, merchant, result.LineID).
			Limit(1).Find(&created).Error; err != nil {
			return err
		}
		lineID = created.ID
		if orderID > 0 || state == SettlementStateMatched {
			if err := tx.Table("payment_provider_reconciliation_issue").
				Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND provider_order_id = ? AND resolved_at IS NULL",
					tenant, provider, merchant, result.ProviderOrderID).
				Updates(map[string]any{"resolved_settlement_id": lineID, "resolved_at": gorm.Expr("NOW()")}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		if existing, findErr := func() (SettlementLine, error) {
			var line SettlementLine
			e := s.db.WithContext(ctx).Table("payment_provider_settlement").
				Select("id, line_id, provider_order_id, gross_minor, fee_minor, net_minor, state, discrepancy_code, order_id, attempt_id").
				Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND line_id = ?", tenant, provider, merchant, result.LineID).
				Limit(1).Find(&line).Error
			return line, e
		}(); findErr == nil && existing.ID > 0 {
			result.OK = true
			result.Replay = true
			result.SettlementID = existing.ID
			result.OrderID = existing.OrderID
			result.AttemptID = existing.AttemptID
			result.State = "DISCREPANCY"
			if existing.State == SettlementStateMatched {
				result.State = "MATCHED"
			}
			result.DiscrepancyCode = existing.DiscrepancyCode
			return result
		}
		result.Error = "record settlement line failed"
		return result
	}
	result.OK = true
	result.SettlementID = lineID
	result.OrderID = orderID
	result.AttemptID = attemptID
	result.State = "DISCREPANCY"
	if state == SettlementStateMatched {
		result.State = "MATCHED"
	}
	result.DiscrepancyCode = discrepancyCode
	return result
}

// FinalizeDailyProviderReconciliation 扫描当日已支付订单，为渠道缺失结算明细的订单生成问题单。
func (s *Store) FinalizeDailyProviderReconciliation(ctx context.Context, provider int32, merchantAccountID, dateStr string) (*FinalizeProviderReconciliationResult, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	providerName, _, method, ok := reconciliationProviderMeta(provider)
	if !ok {
		return nil, fmt.Errorf("%w: unsupported provider", ErrInvalid)
	}
	merchantAccountID = strings.TrimSpace(merchantAccountID)
	if merchantAccountID == "" || len(merchantAccountID) > 64 {
		return nil, fmt.Errorf("%w: invalid merchant_account_id", ErrInvalid)
	}
	date, normalizedDate, err := parseSettlementDate(dateStr)
	if err != nil {
		return nil, err
	}
	start := date
	end := date.Add(24 * time.Hour)

	var orders []struct {
		ID              int64      `gorm:"column:id"`
		RequestID       string     `gorm:"column:request_id"`
		AmountFen       int64      `gorm:"column:amount_fen"`
		ProviderOrderID string     `gorm:"column:provider_order_id"`
		PaidAt          *time.Time `gorm:"column:paid_at"`
	}
	if err := s.db.WithContext(ctx).Table("payment_orders").
		Select("id, request_id, amount_fen, provider_order_id, paid_at").
		Where("tenant_id = ? AND status = ? AND method = ? AND paid_at >= ? AND paid_at < ?",
			tenant, PaymentOrderPaid, method, start, end).
		Order("id").Scan(&orders).Error; err != nil {
		return nil, err
	}
	out := &FinalizeProviderReconciliationResult{
		Provider: provider, ProviderName: providerName, MerchantAccountID: merchantAccountID,
		SettlementDate: normalizedDate, PaidFromUnixMillis: start.UnixMilli(), PaidToUnixMillis: end.UnixMilli(),
		ScannedPaidAttemptCount: uint32(len(orders)),
	}
	for _, order := range orders {
		providerOrderID := strings.TrimSpace(order.ProviderOrderID)
		if providerOrderID == "" {
			providerOrderID = order.RequestID
		}
		var settlementID int64
		if err := s.db.WithContext(ctx).Table("payment_provider_settlement").
			Select("id").
			Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND provider_order_id = ?",
				tenant, provider, merchantAccountID, providerOrderID).
			Limit(1).Scan(&settlementID).Error; err != nil {
			return nil, err
		}
		if settlementID > 0 {
			if err := s.db.WithContext(ctx).Table("payment_provider_reconciliation_issue").
				Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND provider_order_id = ? AND resolved_at IS NULL",
					tenant, provider, merchantAccountID, providerOrderID).
				Updates(map[string]any{"resolved_settlement_id": settlementID, "resolved_at": gorm.Expr("NOW()")}).Error; err != nil {
				return nil, err
			}
			continue
		}
		var existing ReconciliationIssue
		if err := s.db.WithContext(ctx).Table("payment_provider_reconciliation_issue").
			Select("id, resolved_at").
			Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND settlement_date = ? AND issue_type = 1 AND attempt_id = ?",
				tenant, provider, merchantAccountID, date, order.ID).
			Limit(1).Find(&existing).Error; err != nil {
			return nil, err
		}
		if existing.ID == 0 {
			if err := s.db.WithContext(ctx).Table("payment_provider_reconciliation_issue").Create(map[string]any{
				"tenant_id": tenant, "provider": provider, "merchant_account_id": merchantAccountID,
				"settlement_date": date, "issue_type": 1, "provider_order_id": providerOrderID,
				"order_id": order.ID, "attempt_id": order.ID, "expected_gross_minor": order.AmountFen,
				"currency": "CNY", "resolved_settlement_id": 0,
				"created_at": gorm.Expr("NOW()"), "resolved_at": nil,
			}).Error; err != nil {
				if !errors.Is(err, gorm.ErrDuplicatedKey) {
					return nil, err
				}
			} else {
				out.NewIssueCount++
			}
		} else if existing.ResolvedAt != nil {
			// 曾经解决但结算明细已不存在，重新打开问题单。
			if err := s.db.WithContext(ctx).Table("payment_provider_reconciliation_issue").
				Where("id = ?", existing.ID).
				Updates(map[string]any{"resolved_at": nil, "resolved_settlement_id": 0}).Error; err != nil {
				return nil, err
			}
		}
	}
	var openMissing int64
	if err := s.db.WithContext(ctx).Table("payment_provider_reconciliation_issue").
		Where("tenant_id = ? AND provider = ? AND merchant_account_id = ? AND settlement_date = ? AND resolved_at IS NULL",
			tenant, provider, merchantAccountID, date).
		Count(&openMissing).Error; err != nil {
		return nil, err
	}
	out.OpenMissingCount = uint32(openMissing)
	return out, nil
}
