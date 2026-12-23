package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"

	"lucky/apps/marketing/marketing"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const marketingQuoteRequestMaxLen = 62

// QuoteRequestID 生成营销报价请求 ID。报价令牌为 "q_"+requestID，
// marketing.quote_locks.quote_token 长度为 64，因此 requestID 最多 62 位。
func QuoteRequestID(requestID string) string {
	if len(requestID) <= marketingQuoteRequestMaxLen {
		return requestID
	}
	sum := sha256.Sum256([]byte(requestID))
	return "hq_" + hex.EncodeToString(sum[:])[:marketingQuoteRequestMaxLen-3]
}

// LoyaltyHoldID 生成积分冻结请求 ID，避免和现金冻结共用同一幂等键。
func LoyaltyHoldID(requestID string) string {
	id := requestID + ":p"
	if len(id) <= 64 {
		return id
	}
	sum := sha256.Sum256([]byte(id))
	return "hp_" + hex.EncodeToString(sum[:])[:61]
}

// ensureMarketingQuote 在资金处理前创建并锁定营销报价；已有报价直接复用。
func ensureMarketingQuote(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, grossFen int64) (*store.QuoteContext, error) {
	if order.QuoteToken != "" {
		locked, err := svcCtx.Marketing.LockQuote(ctx, &marketing.LockQuoteReq{
			RequestId: QuoteRequestID(order.RequestID), QuoteToken: order.QuoteToken,
		})
		if err != nil {
			return nil, err
		}
		if locked.UserId != order.UserID || locked.BoxId != order.PoolID || locked.GrossFen != order.GrossFen {
			return nil, status.Error(codes.FailedPrecondition, "quote does not match current user or pool")
		}
		if locked.Status != "LOCKED" {
			return nil, status.Error(codes.FailedPrecondition, "quote is not locked")
		}
		quote := quoteFromOrder(order)
		if err := validateQuoteContext(quote, grossFen, order); err != nil {
			return nil, err
		}
		return quote, nil
	}

	requestID := QuoteRequestID(order.RequestID)
	quote, err := svcCtx.Marketing.QuoteCheckout(ctx, &marketing.QuoteCheckoutReq{
		RequestId:        requestID,
		UserId:           order.UserID,
		BoxId:            order.PoolID,
		UserCouponId:     order.UserCouponID,
		UseLoyaltyOffset: order.UseLoyaltyOffset,
		GrossFen:         grossFen,
		EntitlementNo:    order.EntitlementNo,
	})
	if err != nil {
		return nil, err
	}
	locked, err := svcCtx.Marketing.LockQuote(ctx, &marketing.LockQuoteReq{
		RequestId: requestID, QuoteToken: quote.QuoteToken,
	})
	if err != nil {
		return nil, err
	}
	if locked.UserId != order.UserID || locked.BoxId != order.PoolID || locked.GrossFen != grossFen {
		_, _ = svcCtx.Marketing.ReleaseQuote(ctx, &marketing.ReleaseQuoteReq{
			RequestId: requestID, QuoteToken: quote.QuoteToken,
		})
		return nil, status.Error(codes.FailedPrecondition, "quote does not match current user or pool")
	}
	if locked.Status != "LOCKED" {
		_, _ = svcCtx.Marketing.ReleaseQuote(ctx, &marketing.ReleaseQuoteReq{
			RequestId: requestID, QuoteToken: quote.QuoteToken,
		})
		return nil, status.Error(codes.FailedPrecondition, "quote is not locked")
	}
	snapshot := &store.QuoteContext{
		QuoteToken:         quote.QuoteToken,
		GrossFen:           quote.GrossFen,
		UserCouponID:       order.UserCouponID,
		CouponNo:           quote.CouponNo,
		CouponDiscountFen:  quote.CouponDiscountFen,
		EntitlementNo:      order.EntitlementNo,
		UseLoyaltyOffset:   order.UseLoyaltyOffset,
		LoyaltyPointsDebit: quote.LoyaltyPointsDebit,
		LoyaltyFen:         quote.LoyaltyFen,
		PayableFen:         quote.PayableFen,
		CashFen:            quote.CashFen,
	}
	if err := validateQuoteContext(snapshot, grossFen, order); err != nil {
		_, _ = svcCtx.Marketing.ReleaseQuote(ctx, &marketing.ReleaseQuoteReq{
			RequestId: requestID, QuoteToken: quote.QuoteToken,
		})
		return nil, err
	}
	if err := svcCtx.Store.SaveQuote(ctx, order.RequestID, *snapshot); err != nil {
		_, _ = svcCtx.Marketing.ReleaseQuote(ctx, &marketing.ReleaseQuoteReq{
			RequestId: requestID, QuoteToken: quote.QuoteToken,
		})
		return nil, mapError(ctx, err)
	}
	order.AmountFen = snapshot.PayableFen
	order.QuoteToken = snapshot.QuoteToken
	order.GrossFen = snapshot.GrossFen
	order.CouponNo = snapshot.CouponNo
	order.CouponDiscountFen = snapshot.CouponDiscountFen
	order.LoyaltyPointsDebit = snapshot.LoyaltyPointsDebit
	order.LoyaltyFen = snapshot.LoyaltyFen
	order.PayableFen = snapshot.PayableFen
	order.CashFen = snapshot.CashFen
	return snapshot, nil
}

func quoteFromOrder(order *store.Order) *store.QuoteContext {
	return &store.QuoteContext{
		QuoteToken:         order.QuoteToken,
		GrossFen:           order.GrossFen,
		UserCouponID:       order.UserCouponID,
		CouponNo:           order.CouponNo,
		CouponDiscountFen:  order.CouponDiscountFen,
		EntitlementNo:      order.EntitlementNo,
		UseLoyaltyOffset:   order.UseLoyaltyOffset,
		LoyaltyPointsDebit: order.LoyaltyPointsDebit,
		LoyaltyFen:         order.LoyaltyFen,
		PayableFen:         order.PayableFen,
		CashFen:            order.CashFen,
	}
}

func validateQuoteContext(quote *store.QuoteContext, grossFen int64, order *store.Order) error {
	if quote == nil || quote.GrossFen != grossFen || quote.PayableFen < 0 || quote.CashFen < 0 ||
		quote.LoyaltyFen < 0 || quote.LoyaltyPointsDebit < 0 || quote.CouponDiscountFen < 0 {
		return status.Error(codes.FailedPrecondition, "promotion quote does not match the published price")
	}
	if quote.CashFen+quote.LoyaltyFen != quote.PayableFen ||
		quote.GrossFen-quote.CouponDiscountFen != quote.PayableFen ||
		quote.PayableFen > quote.GrossFen {
		return status.Error(codes.FailedPrecondition, "promotion quote amount mismatch")
	}
	if quote.UserCouponID > 0 && quote.CouponNo == "" {
		return status.Error(codes.FailedPrecondition, "promotion quote did not apply the coupon")
	}
	if quote.UserCouponID == 0 && quote.EntitlementNo == "" && (quote.CouponNo != "" || quote.CouponDiscountFen != 0) {
		return status.Error(codes.FailedPrecondition, "promotion quote applied an unexpected coupon")
	}
	if quote.EntitlementNo != "" {
		if quote.UserCouponID != 0 || quote.CouponNo != "" || quote.UseLoyaltyOffset || quote.LoyaltyPointsDebit != 0 ||
			quote.LoyaltyFen != 0 || quote.CouponDiscountFen != quote.GrossFen || quote.CashFen != 0 || quote.PayableFen != 0 {
			return status.Error(codes.FailedPrecondition, "promotion quote applied an invalid entitlement")
		}
	}
	if !quote.UseLoyaltyOffset && quote.LoyaltyPointsDebit != 0 {
		return status.Error(codes.FailedPrecondition, "promotion quote applied an unexpected loyalty offset")
	}
	if order != nil && order.PaymentMethod != int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET) &&
		quote.LoyaltyPointsDebit != 0 {
		return status.Error(codes.FailedPrecondition, "external payment does not accept loyalty offset")
	}
	return nil
}

func releaseMarketingQuote(ctx context.Context, svcCtx *svc.ServiceContext, requestID, token string) error {
	if token == "" {
		return nil
	}
	_, err := svcCtx.Marketing.ReleaseQuote(ctx, &marketing.ReleaseQuoteReq{
		RequestId: QuoteRequestID(requestID), QuoteToken: token,
	})
	if status.Code(err) == codes.NotFound {
		return nil
	}
	return err
}

func commitMarketingQuote(ctx context.Context, svcCtx *svc.ServiceContext, token string) error {
	if token == "" {
		return nil
	}
	_, err := svcCtx.Marketing.CommitQuote(ctx, &marketing.CommitQuoteReq{QuoteToken: token})
	return err
}
