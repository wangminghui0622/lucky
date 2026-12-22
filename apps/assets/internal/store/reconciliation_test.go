package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

func TestProviderReconciliationFlow(t *testing.T) {
	s := openAssetsTestStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	now := time.Now().UnixNano()
	merchant := fmt.Sprintf("merchant-recon-%d", now)
	date := time.Now().UTC().Format("2006-01-02")

	requestID1 := fmt.Sprintf("recon-pay-1-%d", now)
	requestID2 := fmt.Sprintf("recon-pay-2-%d", now)
	providerOrderID1 := fmt.Sprintf("bank-order-1-%d", now)
	providerOrderID2 := fmt.Sprintf("bank-order-2-%d", now)
	lineID1 := fmt.Sprintf("line-1-%d", now)
	lineID2 := fmt.Sprintf("line-2-%d", now)
	userID := int64(981101)

	t.Cleanup(func() {
		for _, requestID := range []string{requestID1, requestID2} {
			eventKeys := []string{"payment:" + requestID + ":created", "payment:" + requestID + ":paid"}
			for _, key := range eventKeys {
				_ = s.db.Exec(`DELETE FROM kernel_effects WHERE tenant_id=1 AND aggregate_key=?`, key).Error
				_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type='outbox.event' AND aggregate_key=?`, key).Error
			}
			_ = s.db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
				PaymentOrderAggregateType, requestID).Error
			_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
				PaymentOrderAggregateType, requestID).Error
		}
		_ = s.db.Exec(`DELETE FROM payment_callbacks WHERE tenant_id=1 AND request_id IN (?,?)`, requestID1, requestID2).Error
		_ = s.db.Exec(`DELETE FROM payment_provider_settlement WHERE tenant_id=1 AND merchant_account_id=?`, merchant).Error
		_ = s.db.Exec(`DELETE FROM payment_provider_reconciliation_issue WHERE tenant_id=1 AND merchant_account_id=?`, merchant).Error
		_ = s.db.Exec(`DELETE FROM payment_orders WHERE tenant_id=1 AND request_id IN (?,?)`, requestID1, requestID2).Error
	})

	createPaid := func(requestID, providerOrderID string, amount int64) int64 {
		if _, err := s.CreatePayment(ctx, requestID, userID, amount, 4, "recon test", "bank",
			providerOrderID, "", "{}", "{}", time.Now().Add(time.Hour)); err != nil {
			t.Fatalf("create payment %s: %v", requestID, err)
		}
		if _, err := s.MarkPaymentPaid(ctx, "bank", providerOrderID, requestID, "evt-"+requestID, "{}"); err != nil {
			t.Fatalf("mark paid %s: %v", requestID, err)
		}
		var id int64
		if err := s.db.Raw(`SELECT id FROM payment_orders WHERE tenant_id=1 AND request_id=?`, requestID).Scan(&id).Error; err != nil {
			t.Fatalf("load payment id: %v", err)
		}
		return id
	}
	orderID1 := createPaid(requestID1, providerOrderID1, 1000)
	orderID2 := createPaid(requestID2, providerOrderID2, 2000)

	empty, err := s.GetDailyProviderReconciliation(ctx, ReconciliationProviderHuifu, merchant, date)
	if err != nil {
		t.Fatalf("get empty reconciliation: %v", err)
	}
	if empty.Summary.LineCount != 0 || empty.Summary.OpenMissingCount != 0 {
		t.Fatalf("unexpected empty summary: %+v", empty.Summary)
	}

	record, err := s.RecordProviderSettlementLines(ctx, ReconciliationProviderHuifu, merchant, date, []SettlementLineInput{{
		LineID: lineID1, ProviderOrderID: providerOrderID1,
		GrossMinor: 1000, FeeMinor: 10, NetMinor: 990, Currency: "CNY",
	}})
	if err != nil {
		t.Fatalf("record matched line: %v", err)
	}
	if record.SuccessCount != 1 || record.FailureCount != 0 || len(record.Results) != 1 {
		t.Fatalf("unexpected record result: %+v", record)
	}
	matched := record.Results[0]
	if !matched.OK || matched.State != "MATCHED" || matched.OrderID != orderID1 {
		t.Fatalf("unexpected matched result: %+v", matched)
	}

	// 重复录入同一明细应幂等返回 replay。
	replay, err := s.RecordProviderSettlementLines(ctx, ReconciliationProviderHuifu, merchant, date, []SettlementLineInput{{
		LineID: lineID1, ProviderOrderID: providerOrderID1,
		GrossMinor: 1000, FeeMinor: 10, NetMinor: 990, Currency: "CNY",
	}})
	if err != nil {
		t.Fatalf("replay matched line: %v", err)
	}
	if replay.SuccessCount != 1 || !replay.Results[0].Replay || replay.Results[0].State != "MATCHED" {
		t.Fatalf("unexpected replay result: %+v", replay)
	}

	finalized, err := s.FinalizeDailyProviderReconciliation(ctx, ReconciliationProviderHuifu, merchant, date)
	if err != nil {
		t.Fatalf("finalize reconciliation: %v", err)
	}
	if finalized.ScannedPaidAttemptCount < 2 || finalized.NewIssueCount != 1 || finalized.OpenMissingCount != 1 {
		t.Fatalf("unexpected finalize result: %+v", finalized)
	}

	withIssue, err := s.GetDailyProviderReconciliation(ctx, ReconciliationProviderHuifu, merchant, date)
	if err != nil {
		t.Fatalf("get reconciliation with issue: %v", err)
	}
	if withIssue.Summary.LineCount != 1 || withIssue.Summary.MatchedCount != 1 ||
		withIssue.Summary.OpenMissingCount != 1 || withIssue.Summary.GrossMinor != 1000 ||
		withIssue.Summary.FeeMinor != 10 || withIssue.Summary.NetMinor != 990 {
		t.Fatalf("unexpected summary with issue: %+v", withIssue.Summary)
	}
	if len(withIssue.Issues) != 1 || withIssue.Issues[0].ResolvedAt != nil ||
		withIssue.Issues[0].OrderID != orderID2 || withIssue.Issues[0].ExpectedGrossMinor != 2000 {
		t.Fatalf("unexpected issue: %+v", withIssue.Issues)
	}

	resolved, err := s.RecordProviderSettlementLines(ctx, ReconciliationProviderHuifu, merchant, date, []SettlementLineInput{{
		LineID: lineID2, ProviderOrderID: providerOrderID2,
		GrossMinor: 2000, FeeMinor: 20, NetMinor: 1980, Currency: "CNY",
	}})
	if err != nil {
		t.Fatalf("record second line: %v", err)
	}
	if resolved.SuccessCount != 1 || resolved.Results[0].State != "MATCHED" {
		t.Fatalf("unexpected second line result: %+v", resolved)
	}

	final, err := s.GetDailyProviderReconciliation(ctx, ReconciliationProviderHuifu, merchant, date)
	if err != nil {
		t.Fatalf("get final reconciliation: %v", err)
	}
	if final.Summary.LineCount != 2 || final.Summary.MatchedCount != 2 ||
		final.Summary.OpenMissingCount != 0 || final.Summary.GrossMinor != 3000 {
		t.Fatalf("unexpected final summary: %+v", final.Summary)
	}
	if len(final.Issues) != 1 || final.Issues[0].ResolvedAt == nil || final.Issues[0].ResolvedSettlementID == 0 {
		t.Fatalf("issue should be resolved: %+v", final.Issues)
	}

	// 金额不一致应标记差异。
	requestID3 := fmt.Sprintf("recon-pay-3-%d", now)
	providerOrderID3 := fmt.Sprintf("bank-order-3-%d", now)
	t.Cleanup(func() {
		eventKeys := []string{"payment:" + requestID3 + ":created", "payment:" + requestID3 + ":paid"}
		for _, key := range eventKeys {
			_ = s.db.Exec(`DELETE FROM kernel_effects WHERE tenant_id=1 AND aggregate_key=?`, key).Error
			_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type='outbox.event' AND aggregate_key=?`, key).Error
		}
		_ = s.db.Exec(`DELETE FROM kernel_aggregate_events WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			PaymentOrderAggregateType, requestID3).Error
		_ = s.db.Exec(`DELETE FROM kernel_aggregates WHERE tenant_id=1 AND aggregate_type=? AND aggregate_key=?`,
			PaymentOrderAggregateType, requestID3).Error
		_ = s.db.Exec(`DELETE FROM payment_callbacks WHERE tenant_id=1 AND request_id=?`, requestID3).Error
		_ = s.db.Exec(`DELETE FROM payment_orders WHERE tenant_id=1 AND request_id=?`, requestID3).Error
	})
	createPaid(requestID3, providerOrderID3, 500)
	mismatch, err := s.RecordProviderSettlementLines(ctx, ReconciliationProviderHuifu, merchant, date, []SettlementLineInput{{
		LineID: fmt.Sprintf("line-3-%d", now), ProviderOrderID: providerOrderID3,
		GrossMinor: 600, FeeMinor: 6, NetMinor: 594, Currency: "CNY",
	}})
	if err != nil {
		t.Fatalf("record mismatch line: %v", err)
	}
	if mismatch.Results[0].State != "DISCREPANCY" || mismatch.Results[0].DiscrepancyCode != "AMOUNT_MISMATCH" {
		t.Fatalf("unexpected mismatch result: %+v", mismatch.Results[0])
	}
}
