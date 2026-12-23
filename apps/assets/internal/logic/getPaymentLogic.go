package logic

import (
	"context"
	"fmt"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/payment"
	"lucky/apps/assets/internal/store"
	"lucky/apps/assets/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPaymentLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPaymentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPaymentLogic {
	return &GetPaymentLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetPaymentLogic) GetPayment(in *assets.GetPaymentRequest) (*assets.PaymentResponse, error) {
	p, err := l.svcCtx.Store.GetPayment(l.ctx, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	p = l.syncFromProvider(p)
	return &assets.PaymentResponse{Payment: toPayment(p)}, nil
}

// syncFromProvider keeps polling usable when the channel callback is delayed
// or cannot reach the local test environment. Querying is throttled per
// request_id so short polling intervals do not hammer the provider.
func (l *GetPaymentLogic) syncFromProvider(p *store.Payment) *store.Payment {
	if p == nil || (p.Status != store.PaymentOrderCreated && p.Status != store.PaymentOrderPaying) {
		return p
	}
	provider := providerForStoredPayment(l.svcCtx, p.Method, p.Provider)
	if provider == nil || p.RequestID == "" {
		return p
	}
	if !l.allowProviderQuery(p.RequestID) {
		return p
	}
	ctx, cancel := context.WithTimeout(l.ctx, 8*time.Second)
	defer cancel()
	result, err := provider.Query(ctx, payment.QueryInput{
		RequestID:       p.RequestID,
		ProviderOrderID: p.ProviderOrderID,
	})
	if err != nil {
		// Pending Alipay orders may not exist yet at the provider; keep the
		// local status and let the next poll or callback advance it.
		l.Logger.Debugf("sync payment query request_id=%s: %v", p.RequestID, err)
		return p
	}
	if !result.Paid {
		return p
	}
	if result.AmountFen > 0 && result.AmountFen != p.AmountFen {
		l.Logger.Errorf("sync payment amount mismatch request_id=%s expected=%d got=%d",
			p.RequestID, p.AmountFen, result.AmountFen)
		return p
	}
	providerPaymentID := strings.TrimSpace(result.ProviderID)
	if providerPaymentID == "" {
		providerPaymentID = firstNonEmpty(p.ProviderOrderID, p.RequestID)
	}
	paid, err := l.svcCtx.Store.MarkPaymentPaid(l.ctx, provider.Name(), providerPaymentID, p.RequestID,
		"sync:"+p.RequestID, "provider-query")
	if err != nil {
		l.Logger.Errorf("sync payment mark paid request_id=%s: %v", p.RequestID, err)
		return p
	}
	return paid
}

func (l *GetPaymentLogic) allowProviderQuery(requestID string) bool {
	if l.svcCtx.Redis == nil {
		return true
	}
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil {
		return true
	}
	key := fmt.Sprintf("assets:pay:query:%d:%s", tenant, requestID)
	ok, err := l.svcCtx.Redis.SetNX(l.ctx, key, "1", 2*time.Second).Result()
	if err != nil {
		return true
	}
	return ok
}
