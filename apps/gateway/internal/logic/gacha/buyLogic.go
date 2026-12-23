package gacha

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"strings"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BuyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 购买抽赏（钱包同步出结果；外部支付返回支付参数）
func NewBuyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BuyLogic {
	return &BuyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BuyLogic) Buy(req *types.BuyReq) (*types.BuyResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	idempotencyKey := strings.TrimSpace(req.IdempotencyKey)
	if idempotencyKey == "" {
		return nil, status.Error(codes.InvalidArgument, "Idempotency-Key is required")
	}
	requestID := idempotencyKey
	seed := strings.TrimSpace(req.EngineSeed)
	if seed == "" {
		sum := sha256.Sum256([]byte(requestID))
		seed = hex.EncodeToString(sum[:])
	} else {
		decoded, decodeErr := hex.DecodeString(seed)
		if len(seed) != 64 || decodeErr != nil || len(decoded) != 32 {
			return nil, status.Error(codes.InvalidArgument, "engineSeed must be 64 hex characters")
		}
	}
	method := strings.ToUpper(strings.TrimSpace(req.PaymentMethod))
	if method == "" {
		method = "WALLET"
	}
	if method == "BANK_CARD" {
		return nil, status.Error(codes.InvalidArgument, "unsupported payment method")
	}
	resp, err := l.svcCtx.TradeRpc.Buy(l.ctx, &trade.BuyRequest{
		RequestId:           requestID,
		IdempotencyKey:      idempotencyKey,
		UserId:              userID,
		PoolId:              req.PoolId,
		Count:               req.Count,
		PaymentMethod:       paymentMethod(method),
		EngineSeed:          seed,
		UserCouponId:        req.UserCouponId,
		UseLoyaltyOffset:    req.UseLoyaltyOffset,
		EligibilityFacts:    eligibilityFacts(req.EligibilityFacts),
		DeviceId:            req.DeviceId,
		RiskNumericFeatures: req.RiskNumericFeatures,
		RiskContext:         req.RiskContext,
	})
	if err != nil {
		return nil, err
	}
	return toBuyResp(resp.Order, resp.Payment), nil
}

func eligibilityFacts(in map[string]types.EligibilityFact) map[string]*trade.EligibilityFact {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]*trade.EligibilityFact, len(in))
	for key, fact := range in {
		item := &trade.EligibilityFact{}
		switch {
		case len(fact.StringList) > 0:
			item.Value = &trade.EligibilityFact_StringList{
				StringList: &trade.EligibilityStringList{Values: fact.StringList},
			}
		case fact.StringValue != nil:
			item.Value = &trade.EligibilityFact_StringValue{StringValue: *fact.StringValue}
		case fact.BoolValue != nil:
			item.Value = &trade.EligibilityFact_BoolValue{BoolValue: *fact.BoolValue}
		case fact.IntValue != nil:
			item.Value = &trade.EligibilityFact_IntValue{IntValue: *fact.IntValue}
		default:
			continue
		}
		out[key] = item
	}
	if len(out) == 0 {
		return nil
	}
	return out
}
