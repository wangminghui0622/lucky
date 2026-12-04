package logic

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"strconv"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/base/base"
	"lucky/apps/gacha/gacha"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// engineSeedHexLength 是 engine_seed 的十六进制字符长度：32 字节 = 64 个字符。
const engineSeedHexLength = 64

type BuyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBuyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BuyLogic {
	return &BuyLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// Buy 是对外统一的购买入口，当前覆盖两种玩法：
//   - 吉祥赏：mode=1，走本地钱包/外部支付 + gacha Reserve/Draw；
//   - 无限赏：pool_id 落在 2000001..3000000，走 buyInfinite。
//
// 对对碰不走这里，它由 gateway MatchLogic.Purchase 直接编排
// marketing 报价 + assets 钱包 + match StartSession。
//
// 所有分支都以 request_id 为幂等键：
// 同一个 request_id 重试会读回已有订单，不会重复扣款；
// 外部支付只创建支付单并返回 pay_url，真正的扣款/抽奖在支付回调或查单确认后推进。
func (l *BuyLogic) Buy(in *trade.BuyRequest) (*trade.BuyResponse, error) {
	// 租户从 RPC metadata/context 注入，后续所有 DB 查询和下游 RPC 都依赖它。
	if _, err := tenantID(l.ctx); err != nil {
		return nil, err
	}
	// 基本参数校验：request_id 必填，购买数量限制 1..100，支付方式必须是已知枚举。
	if in.RequestId == "" || in.UserId <= 0 || in.PoolId <= 0 || in.Count < 1 || in.Count > store.MaxPurchaseCount {
		return nil, status.Error(codes.InvalidArgument, "invalid buy request")
	}
	if in.PaymentMethod < trade.PaymentMethod_PAYMENT_METHOD_WALLET ||
		in.PaymentMethod > trade.PaymentMethod_PAYMENT_METHOD_BANK_CARD {
		return nil, status.Error(codes.InvalidArgument, "invalid payment method")
	}
	if err := validateEngineSeed(in.EngineSeed); err != nil {
		return nil, err
	}
	// 同一个 request_id 的并发请求在 trade 层串行化：
	// 后到的请求等前一个完成后再读回订单，避免多个 goroutine 同时穿透到 gacha Reserve/Draw。
	unlock, err := l.lockBuyRequest(in.RequestId)
	if err != nil {
		return nil, err
	}
	defer unlock()

	// 统一幂等校验：先读一次订单，参数不一致直接拒绝。
	// 必须在无限赏/吉祥赏、钱包/外部支付分流之前完成，避免某个分支校验缺失导致串单。
	if existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId); err == nil {
		if err := validateBuyRequest(existing, in); err != nil {
			return nil, err
		}
		if err := validateSeed(existing, in.EngineSeed); err != nil {
			return nil, err
		}
		return l.resumeExisting(existing)
	} else if !errors.Is(err, store.ErrNotFound) {
		return nil, mapError(l.ctx, err)
	}

	// 无限赏：按 pool_id 区间分流。
	// 无限赏没有“选桶/占库存”，但购买语义仍是 price_fen × count，
	// 所以复用同一个 Buy 入口，只把后续抽奖换成 Infinite().Draw。
	if isInfinitePool(in.PoolId) { //无限赏
		if in.PaymentMethod != trade.PaymentMethod_PAYMENT_METHOD_WALLET { //非钱包 (支付宝，微信，银行卡)
			// 无限赏外部支付：创建 trade 订单 + assets 支付单，返回 pay_url。
			// 支付成功后由 paymentFlow.syncInfinitePaid 推进抽奖。
			resp, err := NewCreatePaymentLogic(l.ctx, l.svcCtx).createPayment(&trade.CreatePaymentRequest{
				RequestId: in.RequestId, UserId: in.UserId, PoolId: in.PoolId,
				Count: in.Count, Method: in.PaymentMethod, EngineSeed: in.EngineSeed,
			})
			if err != nil {
				return nil, err
			}
			return &trade.BuyResponse{Order: resp.Order, Payment: resp.Payment}, nil
		}
		// 无限赏钱包同步支付：直接冻结余额并出奖。
		return l.buyInfinite(in)
	}

	// 吉祥赏外部支付：同样先落 trade 订单和 assets 支付单，返回支付参数。
	// 支付成功后由 paymentFlow.sync 调 Gacha.Draw 并完成发奖。
	if in.PaymentMethod != trade.PaymentMethod_PAYMENT_METHOD_WALLET { //非钱包 (支付宝，微信，银行卡)
		resp, err := NewCreatePaymentLogic(l.ctx, l.svcCtx).createPayment(&trade.CreatePaymentRequest{
			RequestId:  in.RequestId,
			UserId:     in.UserId,
			PoolId:     in.PoolId,
			Count:      in.Count,
			Method:     in.PaymentMethod,
			EngineSeed: in.EngineSeed,
		})
		if err != nil {
			return nil, err
		}
		return &trade.BuyResponse{Order: resp.Order, Payment: resp.Payment}, nil
	}

	// 以下为吉祥赏钱包同步购买。
	// 首次请求：创建 CREATED 订单。amount 先置 0，等 Reserve 拿到服务端定价后再回填。
	expireAt := time.Now().Add(5 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, requestHash(in.UserId, in.PoolId, in.Count, int32(in.PaymentMethod)),
		in.UserId, in.PoolId, store.ModeGashapon, in.Count, 0, int32(in.PaymentMethod), in.EngineSeed, expireAt)
	if err != nil {
		// 并发下同一个 request_id 可能已被另一个请求插入成功；读回后必须重新校验参数。
		if existing, e := l.svcCtx.Store.Get(l.ctx, in.RequestId); e == nil {
			if verr := validateBuyRequest(existing, in); verr != nil {
				return nil, verr
			}
			if verr := validateSeed(existing, in.EngineSeed); verr != nil {
				return nil, verr
			}
			return l.resumeExisting(existing)
		}
		return nil, mapError(l.ctx, err)
	}
	return l.run(order)
}

// resumeExisting 按已有订单的玩法和支付方式继续状态机，避免重复创建订单。
func (l *BuyLogic) resumeExisting(order *store.Order) (*trade.BuyResponse, error) {
	if order.PaymentMethod == int32(trade.PaymentMethod_PAYMENT_METHOD_WALLET) {
		if order.Mode == store.ModeInfinite {
			return l.runInfinite(order)
		}
		return l.run(order)
	}
	// 外部支付直接复用 CreatePayment 的补查/详情逻辑，避免再次按 request_id 查订单。
	resp, err := NewCreatePaymentLogic(l.ctx, l.svcCtx).resume(order)
	if err != nil {
		return nil, err
	}
	return &trade.BuyResponse{Order: resp.Order, Payment: resp.Payment}, nil
}

// validateBuyRequest 统一校验同一个幂等键的参数一致性。
func validateBuyRequest(order *store.Order, in *trade.BuyRequest) error {
	return validateOrderParams(order, in.UserId, in.PoolId, in.Count, in.PaymentMethod)
}

func validateSeed(order *store.Order, seed string) error {
	if order.EngineSeed != "" && seed != "" && order.EngineSeed != seed {
		return status.Error(codes.FailedPrecondition, "request_id already used with a different engine_seed")
	}
	return nil
}

// validateEngineSeed 校验客户端种子格式：必须是 32 字节十六进制，不支持缺省。
func validateEngineSeed(seed string) error {
	if len(seed) != engineSeedHexLength {
		return status.Error(codes.InvalidArgument, "engine_seed must be 64 hex characters")
	}
	if _, err := hex.DecodeString(seed); err != nil {
		return status.Error(codes.InvalidArgument, "engine_seed must be 64 hex characters")
	}
	return nil
}

// validateOrderParams 校验订单与本次请求是否完全一致。
// pool_id 同时决定玩法 mode，因此 mode 不一致也视为串单。
func validateOrderParams(order *store.Order, userID, poolID int64, count int32, method trade.PaymentMethod) error {
	expectedMode := store.ModeGashapon
	if isInfinitePool(poolID) {
		expectedMode = store.ModeInfinite
	}
	if order.UserID != userID || order.PoolID != poolID || order.Count != count ||
		order.PaymentMethod != int32(method) || order.Mode != expectedMode {
		return status.Error(codes.FailedPrecondition, "request_id already used with different parameters")
	}
	return nil
}

// run 是可重入的吉祥赏钱包购买状态机。
//
// 订单状态推进：
//
//	0 CREATED  -> 资格校验 -> Gacha.Reserve -> 风控 -> 1 RESERVED
//	1 RESERVED -> Assets.Hold  现金            -> 2 PAYING
//	2 PAYING   -> Gacha.Draw  占库存/出奖      -> 4 DRAWN
//	4 DRAWN    -> Assets.CaptureHold -> trade Grant -> 5 GRANTED
//
// 每一步都按 request_id 幂等：
//   - Reserve/Hold/Draw/Capture 在各自服务内用 request_id 去重；
//   - 超时或进程崩溃后，用同一个 request_id 重新调用会从当前订单状态继续；
//   - 中间状态不逐段落库，只在成功/最终失败时写一次订单状态，减少事务次数。
func (l *BuyLogic) run(order *store.Order) (*trade.BuyResponse, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	// 使用 WithoutCancel：即使客户端断开，后续 Hold/Draw/Grant 也要继续推进，
	// 避免留下“已扣款但未出奖”的半成品。
	ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
	// from 记录进入状态机前的状态，用于 order_state_logs 审计。
	from := order.OrderStatus

	// 只有这些状态允许继续推进；FAILED/GRANTED/CLOSED 等直接返回已有结果。
	switch order.OrderStatus {
	case store.OrderStatusCreated, store.OrderStatusReserved, store.OrderStatusPaying, store.OrderStatusDrawn:
	default:
		return l.response(order)
	}

	var gOrder *gacha.Order

	// 阶段 1：订单刚创建，完成资格校验、库存预占和风控。
	if order.OrderStatus == store.OrderStatusCreated {
		// 1.1 资格校验：只做准入，不扣库存、不扣钱。
		// 拒绝时决策日志已落库，订单直接置 FAILED。
		if _, err := l.svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID, Scene: "DRAW",
		}); err != nil {
			// 网络超时等不确定错误保留 CREATED，重试时继续评估；只有确定拒绝才置失败。
			if isDefinite(err) {
				_ = l.fail(ctx, order, "eligibility check failed")
			}
			return nil, err
		}
		// 1.2 预占赏池库存：gacha 内部选桶并扣 remaining，写 gashapon_orders(RESERVED)。
		// 同一个 request_id 重试会读回已有预占，不会重复扣桶。
		reserve, err := l.svcCtx.Gacha.Reserve(ctx, &gacha.ReserveRequest{
			RequestId: order.RequestID, PoolId: order.PoolID, UserId: order.UserID,
			Count: order.Count, PaymentMethod: gacha.PaymentMethod(order.PaymentMethod),
			ExpireAt: order.ExpireAt.Unix(), EngineSeed: order.EngineSeed,
		})
		if err != nil {
			// 只有“确定失败”才把订单置失败；网络超时等不确定错误保留 CREATED，
			// 让同一个 request_id 重试时继续查/继续预占。
			if isDefinite(err) {
				_ = l.fail(ctx, order, "reserve failed")
			}
			return nil, err
		}
		if reserve.Order == nil {
			_ = l.fail(ctx, order, "reserve returned empty order")
			return nil, status.Error(codes.Internal, "reserve returned empty order")
		}
		// 金额以 gacha 服务端定价为准，避免客户端传参篡改。
		order.AmountFen = reserve.Order.AmountFen
		// 1.3 风控：需要订单金额，所以必须放在 Reserve 之后。
		// 命中后 abort 会释放钱包冻结（如果有）和桶预占，并把订单置 FAILED。
		if _, err := l.svcCtx.Base.RiskEvaluate(ctx, &base.RiskEvaluateReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID,
			Scene: "DRAW", AmountFen: order.AmountFen,
		}); err != nil {
			// 命中风控是确定失败，需要释放预占；超时等不确定错误保留预占，重试继续评估。
			if isDefinite(err) {
				if abortErr := l.abort(ctx, order, "risk check failed"); abortErr != nil {
					return nil, abortErr
				}
			}
			return nil, err
		}
		// 内存状态推进到 RESERVED；不落库，依赖下游幂等和订单最终状态。
		order.OrderStatus, order.PaymentStatus = store.OrderStatusReserved, store.PaymentStatusPaying
	}

	// 阶段 2：预占库存成功后，冻结钱包余额。
	// wallet_holds 的 request_id 与 trade 订单一致，重试不会重复冻结。
	if order.OrderStatus == store.OrderStatusReserved {
		if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
			RequestId: order.RequestID, UserId: order.UserID, WalletKind: assets.WalletKind_WALLET_KIND_CASH,
			AmountFen: order.AmountFen, BizType: "trade", BizId: order.RequestID,
		}); err != nil {
			// 余额不足等确定失败：释放桶预占并置订单 FAILED；
			// 网络超时等不确定错误保留状态，等待重试。
			if isDefinite(err) {
				if abortErr := l.abort(ctx, order, "wallet hold failed"); abortErr != nil {
					return nil, abortErr
				}
			}
			return nil, err
		}
		order.OrderStatus = store.OrderStatusPaying
	}

	// 阶段 3：正式抽奖。
	// gacha 内部完成：分配票号、权重抽奖/占 prize_unit、写参与/记录/奖品/outbox，
	// 并把 gashapon_orders 置为 DRAWN。
	if order.OrderStatus == store.OrderStatusPaying {
		drawn, err := l.svcCtx.Gacha.Draw(ctx, &gacha.DrawRequest{RequestId: order.RequestID, UserId: order.UserID})
		if err != nil {
			if isDefinite(err) {
				if abortErr := l.abort(ctx, order, "draw failed"); abortErr != nil {
					return nil, abortErr
				}
			}
			return nil, err
		}
		gOrder = drawn.Order
		order.OrderStatus = store.OrderStatusDrawn
	}

	// 阶段 4：奖品已产生，把冻结余额真正扣掉，并把 trade 订单置 GRANTED。
	// 注意：CaptureHold 失败不能回滚奖品；保持 DRAWN，下一次同 request_id 查询会继续 capture。
	if order.OrderStatus == store.OrderStatusDrawn {
		if err := l.capture(ctx, order.RequestID); err != nil {
			// 奖品已经产生，不能回滚。下一次同 request_id 查询会继续 capture。
			l.Logger.Errorf("capture failed request_id=%s: %v", order.RequestID, err)
			return l.responseWith(order, gOrder)
		}
		// 写订单终态 + order_state_logs；Grant 内部是事务，失败可安全重试。
		if err := l.svcCtx.Store.Grant(ctx, order.RequestID, order.AmountFen, from); err != nil {
			return nil, mapError(l.ctx, err)
		}
		order.OrderStatus, order.PaymentStatus = store.OrderStatusGranted, store.PaymentStatusPaid
	}
	return l.responseWith(order, gOrder)
}

// abort 是 Draw 之前的业务补偿：
//  1. 释放钱包冻结（可能还没 Hold，所以 NotFound/FailedPrecondition 视为已释放）；
//  2. 释放赏池桶预占；
//  3. 把 trade 订单置 FAILED。
//
// 任意释放步骤遇到不确定错误就直接返回，保留当前订单状态，等待同一个 request_id 重试；
// 这样不会出现“钱已退但桶没退”或“桶已退但订单仍成功”的不可恢复状态。
func (l *BuyLogic) abort(ctx context.Context, order *store.Order, reason string) error {
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: order.RequestID, Reason: reason}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		// 释放失败时保持当前状态，等待重试，避免留下冻结资金。
		return err
	}
	if _, err := l.svcCtx.Gacha.Release(ctx, &gacha.ReleaseRequest{RequestId: order.RequestID, Reason: reason}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	return l.fail(ctx, order, reason)
}

// capture 把 Hold 的冻结金额转为实际扣款。
// assets 内部按 request_id 幂等：已 CAPTURED 时重复调用返回成功。
func (l *BuyLogic) capture(ctx context.Context, requestID string) error {
	_, err := l.svcCtx.Assets.CaptureHold(ctx, &assets.CaptureHoldRequest{RequestId: requestID})
	return err
}

// fail 写订单 FAILED 终态 + order_state_logs。
func (l *BuyLogic) fail(ctx context.Context, order *store.Order, reason string) error {
	return l.svcCtx.Store.Fail(ctx, order.RequestID, order.AmountFen, order.OrderStatus, reason)
}

func (l *BuyLogic) response(order *store.Order) (*trade.BuyResponse, error) {
	if order == nil {
		return nil, status.Error(codes.NotFound, "order not found")
	}
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
	g, _ := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: order.RequestID, UserId: order.UserID})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return l.responseWith(order, gOrder)
}

func (l *BuyLogic) responseWith(order *store.Order, gOrder *gacha.Order) (*trade.BuyResponse, error) {
	if gOrder == nil && order.OrderStatus >= store.OrderStatusDrawn {
		tenant, err := tenantID(l.ctx)
		if err == nil {
			ctx := tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant)
			if g, e := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: order.RequestID, UserId: order.UserID}); e == nil {
				gOrder = g.Order
			}
		}
	}
	return &trade.BuyResponse{Order: toOrder(order, gOrder)}, nil
}

// isDefinite 判断下游错误是否“确定失败”。
// 确定失败可以直接把订单置 FAILED；超时/Unavailable/Internal 等不确定错误则保留状态，
// 让客户端用同一个 request_id 重试，避免误杀一笔可能已经成功的预占或扣款。
func isDefinite(err error) bool {
	switch status.Code(err) {
	case codes.InvalidArgument, codes.NotFound, codes.FailedPrecondition,
		codes.ResourceExhausted, codes.PermissionDenied, codes.AlreadyExists:
		return true
	default:
		return false
	}
}

// lockBuyRequest 用 Redis SET NX 对同一个 request_id 加短锁。
// 并发重复请求会等待前一个请求完成，然后读回同一订单，而不是重复 Reserve/Draw。
func (l *BuyLogic) lockBuyRequest(requestID string) (func(), error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	key := "trade:buy:lock:" + strconv.FormatInt(tenant, 10) + ":" + requestID
	token := uuid.NewString()
	deadline := time.Now().Add(5 * time.Second)
	for {
		ok, err := l.svcCtx.Redis.SetNX(l.ctx, key, token, 60*time.Second).Result()
		if err != nil {
			return nil, status.Error(codes.Unavailable, "acquire buy lock failed")
		}
		if ok {
			return func() {
				const script = `if redis.call("get", KEYS[1]) == ARGV[1] then return redis.call("del", KEYS[1]) else return 0 end`
				_, _ = l.svcCtx.Redis.Eval(context.Background(), script, []string{key}, token).Result()
			}, nil
		}
		if time.Now().After(deadline) {
			return nil, status.Error(codes.Aborted, "same request is still processing, retry")
		}
		time.Sleep(20 * time.Millisecond)
	}
}

func mustTenant(ctx context.Context) int64 {
	id, _ := tenantID(ctx)
	return id
}

func requestHash(userID, poolID int64, count, method int32) string {
	return fmt.Sprintf("%d:%d:%d:%d", userID, poolID, count, method)
}
