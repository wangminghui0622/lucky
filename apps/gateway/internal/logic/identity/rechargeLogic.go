package identity

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	rechargeBiz               = "miniapp_recharge"
	rechargeLedgerBiz         = "miniapp_recharge"
	rechargeExpireDuration    = 15 * time.Minute
	maxRechargeAmountFen      = int64(100000000)
	maxRechargeRequestIDBytes = 60
)

type rechargePaymentMeta struct {
	Biz       string `json:"biz"`
	RequestId string `json:"requestId"`
	UserId    int64  `json:"userId"`
	AmountFen int64  `json:"amountFen"`
	Channel   string `json:"channel"`
}

type RechargeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// NewRechargeLogic creates the legacy mock recharge logic.
func NewRechargeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RechargeLogic {
	return &RechargeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

// Recharge is kept for backward compatibility with old clients. New clients
// should use CreateRechargeOrder/GetRechargeOrder so money enters through a
// real Alipay payment order.
func (l *RechargeLogic) Recharge(req *types.RechargeReq) (*types.RechargeResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(req.IdempotencyKey)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.AssetsRpc.Credit(l.ctx, &assets.CreditRequest{
		RequestId:  requestID,
		UserId:     userID,
		WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen:  req.AmountFen,
		BizType:    "miniapp_recharge",
		BizId:      requestID,
		Remark:     "miniapp recharge",
	})
	if err != nil {
		return nil, err
	}
	return &types.RechargeResp{BalanceFen: resp.AvailableFen}, nil
}

type RechargeOrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRechargeOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RechargeOrderLogic {
	return &RechargeOrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RechargeOrderLogic) Create(req *types.CreateRechargeOrderReq) (*types.RechargeOrderResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if req.AmountFen <= 0 || req.AmountFen > maxRechargeAmountFen {
		return nil, status.Error(codes.InvalidArgument, "invalid recharge amount")
	}
	requestID, err := normalizeRechargeRequestID(req.IdempotencyKey, req.RequestId)
	if err != nil {
		return nil, err
	}
	meta := rechargePaymentMeta{
		Biz: rechargeBiz, RequestId: requestID, UserId: userID, AmountFen: req.AmountFen, Channel: "ALIPAY",
	}
	rawMeta, err := json.Marshal(meta)
	if err != nil {
		return nil, status.Error(codes.Internal, "encode recharge metadata failed")
	}
	resp, err := l.svcCtx.AssetsRpc.CreatePayment(l.ctx, &assets.CreatePaymentRequest{
		RequestId: requestID,
		UserId:    userID,
		AmountFen: req.AmountFen,
		Method:    assets.PaymentMethod_PAYMENT_METHOD_ALIPAY,
		Subject:   "账户充值",
		ExpireAt:  time.Now().Add(rechargeExpireDuration).Unix(),
		Metadata:  string(rawMeta),
		Channel:   2,
		Scene:     3,
	})
	if err != nil {
		return nil, err
	}
	payment := resp.Payment
	if payment == nil {
		return nil, status.Error(codes.Internal, "create recharge payment returned empty payment")
	}
	if payment.RequestId != requestID || payment.UserId != userID || payment.AmountFen != req.AmountFen {
		return nil, status.Error(codes.Internal, "recharge payment mismatch")
	}
	order, err := l.buildOrderResp(payment)
	if err != nil {
		return nil, err
	}
	if order.Paid {
		balance, err := fulfillRechargePayment(l.ctx, l.svcCtx, payment)
		if err != nil {
			return nil, err
		}
		order.BalanceFen = balance
		order.PayUrl = ""
		order.PayParams = ""
	}
	return order, nil
}

func (l *RechargeOrderLogic) Get(req *types.RechargeOrderReq) (*types.RechargeOrderResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	orderNo := strings.TrimSpace(req.OrderNo)
	if orderNo == "" {
		return nil, status.Error(codes.InvalidArgument, "order_no required")
	}
	resp, err := l.svcCtx.AssetsRpc.GetPayment(l.ctx, &assets.GetPaymentRequest{RequestId: orderNo})
	if err != nil {
		return nil, err
	}
	payment := resp.Payment
	if payment == nil || payment.UserId != userID || !IsRechargePayment(payment) {
		return nil, status.Error(codes.NotFound, "recharge order not found")
	}
	order, err := l.buildOrderResp(payment)
	if err != nil {
		return nil, err
	}
	if order.Paid {
		balance, err := fulfillRechargePayment(l.ctx, l.svcCtx, payment)
		if err != nil {
			return nil, err
		}
		order.BalanceFen = balance
	}
	order.PayUrl = ""
	order.PayParams = ""
	return order, nil
}

func (l *RechargeOrderLogic) buildOrderResp(payment *assets.PaymentOrder) (*types.RechargeOrderResp, error) {
	if payment == nil {
		return nil, status.Error(codes.NotFound, "recharge order not found")
	}
	statusText, paid := rechargeOrderStatus(payment)
	orderID := strings.TrimSpace(payment.ProviderOrderId)
	if orderID == "" {
		orderID = payment.RequestId
	}
	return &types.RechargeOrderResp{
		OrderId:       orderID,
		OrderNo:       payment.RequestId,
		AmountFen:     payment.AmountFen,
		Status:        statusText,
		Paid:          paid,
		PaymentMethod: "ALIPAY",
		PayUrl:        payment.PayUrl,
		PayParams:     payment.PayParams,
	}, nil
}

// ConfirmRechargePayment is called from the gateway payment callback and from
// explicit polling. It is idempotent because Assets.Credit uses the payment
// request_id as its ledger idempotency key.
func ConfirmRechargePayment(ctx context.Context, svcCtx *svc.ServiceContext, requestID string) error {
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		return status.Error(codes.InvalidArgument, "request_id required")
	}
	resp, err := svcCtx.AssetsRpc.GetPayment(ctx, &assets.GetPaymentRequest{RequestId: requestID})
	if err != nil {
		return err
	}
	payment := resp.Payment
	if payment == nil || !IsRechargePayment(payment) {
		return status.Error(codes.NotFound, "recharge payment not found")
	}
	if payment.Status != assets.PaymentStatus_PAYMENT_STATUS_PAID {
		return status.Error(codes.FailedPrecondition, "recharge payment is not paid")
	}
	_, err = fulfillRechargePayment(ctx, svcCtx, payment)
	return err
}

func fulfillRechargePayment(ctx context.Context, svcCtx *svc.ServiceContext, payment *assets.PaymentOrder) (int64, error) {
	if payment == nil || payment.UserId <= 0 || payment.AmountFen <= 0 || strings.TrimSpace(payment.RequestId) == "" {
		return 0, status.Error(codes.FailedPrecondition, "invalid recharge payment")
	}
	if !IsRechargePayment(payment) {
		return 0, status.Error(codes.FailedPrecondition, "payment is not a recharge order")
	}
	creditResp, err := svcCtx.AssetsRpc.Credit(ctx, &assets.CreditRequest{
		RequestId:  payment.RequestId,
		UserId:     payment.UserId,
		WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen:  payment.AmountFen,
		BizType:    rechargeLedgerBiz,
		BizId:      payment.RequestId,
	})
	if err != nil {
		return 0, err
	}
	return creditResp.AvailableFen, nil
}

func rechargeOrderStatus(payment *assets.PaymentOrder) (string, bool) {
	switch payment.Status {
	case assets.PaymentStatus_PAYMENT_STATUS_PAID:
		return "paid", true
	case assets.PaymentStatus_PAYMENT_STATUS_FAILED:
		return "failed", false
	case assets.PaymentStatus_PAYMENT_STATUS_CLOSED:
		return "canceled", false
	case assets.PaymentStatus_PAYMENT_STATUS_REFUNDING:
		return "refunding", false
	case assets.PaymentStatus_PAYMENT_STATUS_REFUNDED:
		return "refunded", false
	default:
		if payment.ExpireAt > 0 && payment.ExpireAt <= time.Now().Unix() {
			return "canceled", false
		}
		return "pending", false
	}
}

// PaymentBiz extracts the business marker stored in payment metadata JSON.
func PaymentBiz(raw string) string {
	var meta struct {
		Biz string `json:"biz"`
	}
	if json.Unmarshal([]byte(raw), &meta) != nil {
		return ""
	}
	return strings.ToLower(strings.TrimSpace(meta.Biz))
}

func IsRechargeBiz(biz string) bool {
	switch strings.ToLower(strings.TrimSpace(biz)) {
	case "recharge", "miniapp_recharge", "wallet_recharge":
		return true
	default:
		return false
	}
}

func IsRechargePayment(payment *assets.PaymentOrder) bool {
	return payment != nil && IsRechargeBiz(PaymentBiz(payment.Metadata))
}

func normalizeRechargeRequestID(idempotencyKey, bodyRequestID string) (string, error) {
	raw := strings.TrimSpace(idempotencyKey)
	if raw == "" {
		raw = strings.TrimSpace(bodyRequestID)
	}
	if raw == "" {
		return "RC" + strings.ReplaceAll(uuid.NewString(), "-", ""), nil
	}
	var b strings.Builder
	for _, r := range raw {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z', r >= '0' && r <= '9', r == '_':
			b.WriteRune(r)
		case r == '-':
			// Hyphens are not accepted by Alipay out_trade_no; remove them so
			// UUID idempotency keys map deterministically to the same order id.
		default:
			return "", status.Error(codes.InvalidArgument, "invalid recharge request id")
		}
	}
	out := b.String()
	if out == "" || len(out) > maxRechargeRequestIDBytes {
		return "", status.Error(codes.InvalidArgument, "invalid recharge request id")
	}
	return out, nil
}
