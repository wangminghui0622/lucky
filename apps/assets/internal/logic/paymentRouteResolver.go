package logic

import (
	"context"
	"hash/fnv"
	"sort"
	"strings"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/payment"
	"lucky/apps/assets/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type resolvedPaymentRoute struct {
	Provider          payment.Provider
	PolicyID          int64
	PolicyVersion     int64
	CandidateID       int64
	ProviderCode      int32
	MerchantAccountID string
}

type paymentRouteCandidate struct {
	ID                int64
	Provider          int32
	MerchantAccountID string
	Priority          int32
	Weight            int32
	Enabled           bool
}

func inferPaymentChannel(method assets.PaymentMethod) int32 {
	switch method {
	case assets.PaymentMethod_PAYMENT_METHOD_WECHAT:
		return 1
	case assets.PaymentMethod_PAYMENT_METHOD_ALIPAY, assets.PaymentMethod_PAYMENT_METHOD_BANK_CARD:
		return 2
	default:
		return 0
	}
}

// paymentProviderSupportsChannel keeps route selection limited to adapters that
// this deployment actually registers. Provider enum follows server_v2
// (1=wechat, 2=alipay); huifu/shouqianba/weibo have no local adapter yet.
func paymentProviderSupportsChannel(provider, channel int32) bool {
	return (provider == 1 && channel == 1) || (provider == 2 && channel == 2)
}

func paymentProviderKeyForCode(code int32) int32 {
	switch code {
	case 1:
		return 3 // wechat plugin key
	case 2:
		return 2 // alipay plugin key
	default:
		return 0
	}
}

func providerForCode(svcCtx *svc.ServiceContext, code int32) payment.Provider {
	key := paymentProviderKeyForCode(code)
	if key == 0 {
		return nil
	}
	return svcCtx.PaymentProviders[key]
}

// providerForStoredPayment resolves the provider that actually created a
// payment. Route policies may select a different configured provider than the
// request method default, so the stored provider name wins.
func providerForStoredPayment(svcCtx *svc.ServiceContext, method int32, providerName string) payment.Provider {
	if name := strings.ToLower(strings.TrimSpace(providerName)); name != "" {
		if provider := payment.FindProvider(svcCtx.PaymentProviders, name); provider != nil {
			return provider
		}
	}
	return svcCtx.PaymentProviders[method]
}

// selectPaymentRouteCandidate is deterministic for a persisted request id:
// candidates with the lowest priority are selected first, and among that
// priority bucket a stable FNV hash picks a provider by weight.
func selectPaymentRouteCandidate(mode, pinnedProvider int32, pinnedMerchant string, channel int32, candidates []paymentRouteCandidate, requestID string) (paymentRouteCandidate, error) {
	eligible := make([]paymentRouteCandidate, 0, len(candidates))
	for _, c := range candidates {
		if !c.Enabled || strings.TrimSpace(c.MerchantAccountID) == "" || c.Weight <= 0 {
			continue
		}
		if !paymentProviderSupportsChannel(c.Provider, channel) {
			continue
		}
		eligible = append(eligible, c)
	}
	switch mode {
	case 2:
		for _, c := range eligible {
			if c.Provider == pinnedProvider && c.MerchantAccountID == pinnedMerchant {
				return c, nil
			}
		}
		return paymentRouteCandidate{}, status.Error(codes.FailedPrecondition, "pinned payment route candidate unavailable")
	case 1:
		if len(eligible) == 0 {
			return paymentRouteCandidate{}, status.Error(codes.FailedPrecondition, "payment route has no enabled candidate")
		}
	default:
		return paymentRouteCandidate{}, status.Error(codes.FailedPrecondition, "unsupported payment route mode")
	}
	sort.SliceStable(eligible, func(i, j int) bool {
		if eligible[i].Priority != eligible[j].Priority {
			return eligible[i].Priority < eligible[j].Priority
		}
		if eligible[i].Provider != eligible[j].Provider {
			return eligible[i].Provider < eligible[j].Provider
		}
		return eligible[i].MerchantAccountID < eligible[j].MerchantAccountID
	})
	bestPriority := eligible[0].Priority
	var total uint64
	for _, c := range eligible {
		if c.Priority != bestPriority {
			break
		}
		total += uint64(c.Weight)
	}
	if total == 0 {
		return paymentRouteCandidate{}, status.Error(codes.FailedPrecondition, "payment route has no enabled candidate")
	}
	h := fnv.New64a()
	_, _ = h.Write([]byte(requestID))
	position := h.Sum64() % total
	for _, c := range eligible {
		if c.Priority != bestPriority {
			break
		}
		weight := uint64(c.Weight)
		if position < weight {
			return c, nil
		}
		position -= weight
	}
	return paymentRouteCandidate{}, status.Error(codes.FailedPrecondition, "payment route has no enabled candidate")
}

func resolvePaymentRoute(ctx context.Context, svcCtx *svc.ServiceContext, method assets.PaymentMethod, channel, scene int32, requestID string) (*resolvedPaymentRoute, error) {
	if channel == 0 {
		channel = inferPaymentChannel(method)
	}
	if channel != 1 && channel != 2 {
		return nil, status.Error(codes.InvalidArgument, "invalid payment channel")
	}
	if scene == 0 {
		scene = 3
	}
	if scene < 1 || scene > 3 {
		return nil, status.Error(codes.InvalidArgument, "invalid payment scene")
	}
	tenant, err := tenantctx.FromContext(ctx)
	if err != nil || tenant <= 0 {
		return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	if svcCtx.DB == nil {
		return nil, nil
	}
	var policy struct {
		ID                      int64  `gorm:"column:id"`
		Mode                    int32  `gorm:"column:mode"`
		PinnedProvider          int32  `gorm:"column:pinned_provider"`
		PinnedMerchantAccountID string `gorm:"column:pinned_merchant_account_id"`
		Version                 int64  `gorm:"column:version"`
	}
	res := svcCtx.DB.WithContext(ctx).Table("payment_route_policy").
		Select("id, mode, pinned_provider, pinned_merchant_account_id, version").
		Where("tenant_id = ? AND channel = ? AND scene = ?", tenant, channel, scene).
		Limit(1).Find(&policy)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return nil, nil
	}
	var rows []struct {
		ID                int64  `gorm:"column:id"`
		Provider          int32  `gorm:"column:provider"`
		MerchantAccountID string `gorm:"column:merchant_account_id"`
		Priority          int32  `gorm:"column:priority"`
		Weight            int32  `gorm:"column:weight"`
		Enabled           int64  `gorm:"column:enabled"`
	}
	if err := svcCtx.DB.WithContext(ctx).Table("payment_route_candidate").
		Select("id, provider, merchant_account_id, priority, weight, enabled").
		Where("policy_id = ?", policy.ID).
		Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	candidates := make([]paymentRouteCandidate, 0, len(rows))
	for _, row := range rows {
		candidates = append(candidates, paymentRouteCandidate{
			ID: row.ID, Provider: row.Provider, MerchantAccountID: row.MerchantAccountID,
			Priority: row.Priority, Weight: row.Weight, Enabled: row.Enabled != 0,
		})
	}
	chosen, err := selectPaymentRouteCandidate(policy.Mode, policy.PinnedProvider,
		policy.PinnedMerchantAccountID, channel, candidates, requestID)
	if err != nil {
		return nil, err
	}
	provider := providerForCode(svcCtx, chosen.Provider)
	if provider == nil {
		return nil, status.Error(codes.FailedPrecondition, "payment provider not configured")
	}
	return &resolvedPaymentRoute{
		Provider: provider, PolicyID: policy.ID, PolicyVersion: policy.Version,
		CandidateID: chosen.ID, ProviderCode: chosen.Provider,
		MerchantAccountID: chosen.MerchantAccountID,
	}, nil
}
