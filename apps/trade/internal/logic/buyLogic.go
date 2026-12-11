package logic

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"lucky/apps/assets/assets"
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

type BuyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBuyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BuyLogic {
	return &BuyLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// Buy 是对外统一的购买入口。先按玩法拆成两条主链路，再在各自链路里处理
// 钱包/外部支付，避免公共流程里反复判断玩法分支：
//   - 吉祥赏：mode=1，走本地钱包/外部支付 + gacha Reserve/Draw；
//   - 无限赏：pool_id 落在 2000001..3000000，走 buyInfiniteFlow。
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
	// 请求参数由 gateway 的 .api 统一校验；trade 只处理业务不变量和幂等。
	// payment_method 已由 gateway 的 oneof 校验，trade 内部不再重复判断。
	unlock, err := l.lockBuyRequest(in.RequestId)
	if err != nil {
		return nil, err
	}
	defer unlock()

	_, factsJSON := normalizeEligibilityFacts(in.EligibilityFacts)
	_, riskJSON := normalizeRiskInput(in.DeviceId, in.RiskNumericFeatures, in.RiskContext)
	idempotencyKey := strings.TrimSpace(in.IdempotencyKey)
	if idempotencyKey == "" {
		idempotencyKey = in.RequestId
	}
	// 统一幂等校验：先读一次订单，参数不一致直接拒绝。
	// 必须在玩法分流之前完成，避免某个分支校验缺失导致串单。
	existing, found, err := l.findExistingOrder(in, idempotencyKey, factsJSON, riskJSON)
	if err != nil {
		return nil, err
	}
	if found {
		return l.resumeExisting(existing)
	}

	// 第一层：按玩法分流。
	if isInfinitePool(in.PoolId) {
		return l.buyInfiniteFlow(in, idempotencyKey, factsJSON, riskJSON)
	}
	return l.buyGashaponFlow(in, idempotencyKey, factsJSON, riskJSON)
}

// buyGashaponFlow 只处理吉祥赏：钱包同步购买或外部支付。
func (l *BuyLogic) buyGashaponFlow(in *trade.BuyRequest, idempotencyKey, factsJSON, riskJSON string) (*trade.BuyResponse, error) {
	if in.PaymentMethod != trade.PaymentMethod_PAYMENT_METHOD_WALLET {
		if in.UseLoyaltyOffset {
			return nil, status.Error(codes.FailedPrecondition, "external payment does not accept loyalty offset")
		}
		return l.buyWithExternalPayment(in)
	}
	// 吉祥赏钱包同步购买：创建 CREATED 订单后进入可重入状态机。
	order, err := l.createGashaponOrder(in, idempotencyKey, factsJSON, riskJSON)
	if err != nil {
		return nil, err
	}
	return l.run(order)
}

// findExistingOrder 按 request_id 读取已有订单并校验参数一致性。
// found=false 表示订单不存在，可以继续创建新订单。
func (l *BuyLogic) findExistingOrder(in *trade.BuyRequest, idempotencyKey, factsJSON, riskJSON string) (*store.Order, bool, error) {
	existing, err := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if errors.Is(err, store.ErrNotFound) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, mapError(l.ctx, err)
	}
	if err := validateBuyRequest(existing, in); err != nil {
		return nil, false, err
	}
	if existing.IdempotencyKey != "" && existing.IdempotencyKey != idempotencyKey {
		return nil, false, status.Error(codes.FailedPrecondition, "request_id already used with a different idempotency_key")
	}
	if factsJSON != "{}" && existing.EligibilityFactsJSON != factsJSON {
		return nil, false, status.Error(codes.FailedPrecondition, "request_id already used with different eligibility facts")
	}
	if riskJSON != "{}" && existing.RiskInputJSON != riskJSON {
		return nil, false, status.Error(codes.FailedPrecondition, "request_id already used with different risk input")
	}
	if err := validateSeed(existing, in.EngineSeed); err != nil {
		return nil, false, err
	}
	return existing, true, nil
}

// buyWithExternalPayment 创建外部支付单并返回支付参数。
func (l *BuyLogic) buyWithExternalPayment(in *trade.BuyRequest) (*trade.BuyResponse, error) {
	resp, err := NewCreatePaymentLogic(l.ctx, l.svcCtx).CreatePayment(&trade.CreatePaymentRequest{
		RequestId: in.RequestId, UserId: in.UserId, PoolId: in.PoolId,
		Count: in.Count, Method: in.PaymentMethod, EngineSeed: in.EngineSeed,
		UserCouponId: in.UserCouponId, UseLoyaltyOffset: in.UseLoyaltyOffset,
		EligibilityFacts: in.EligibilityFacts,
		DeviceId:         in.DeviceId, RiskNumericFeatures: in.RiskNumericFeatures, RiskContext: in.RiskContext,
		IdempotencyKey: in.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	return &trade.BuyResponse{Order: resp.Order, Payment: resp.Payment}, nil
}

// createGashaponOrder 创建吉祥赏钱包订单；并发插入同一 request_id 时读回已有订单。
func (l *BuyLogic) createGashaponOrder(in *trade.BuyRequest, idempotencyKey, factsJSON, riskJSON string) (*store.Order, error) {
	expireAt := time.Now().Add(5 * time.Minute)
	order, err := l.svcCtx.Store.Create(l.ctx, in.RequestId, idempotencyKey, requestHash(in.UserId, in.PoolId, in.Count, int32(in.PaymentMethod), in.UserCouponId, in.UseLoyaltyOffset),
		in.UserId, in.PoolId, store.ModeGashapon, in.Count, 0, int32(in.PaymentMethod), in.UserCouponId, in.UseLoyaltyOffset, factsJSON, riskJSON, in.EngineSeed, expireAt)
	if err == nil {
		return order, nil
	}
	// 并发下同一个 request_id 可能已被另一个请求插入成功；读回后必须重新校验参数。
	existing, getErr := l.svcCtx.Store.Get(l.ctx, in.RequestId)
	if getErr != nil {
		return nil, mapError(l.ctx, err)
	}
	if verr := validateBuyRequest(existing, in); verr != nil {
		return nil, verr
	}
	if verr := validateSeed(existing, in.EngineSeed); verr != nil {
		return nil, verr
	}
	return existing, nil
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
	return validateOrderParams(order, in.UserId, in.PoolId, in.Count, in.PaymentMethod, in.UserCouponId, in.UseLoyaltyOffset)
}

func validateSeed(order *store.Order, seed string) error {
	if order.EngineSeed != "" && seed != "" && order.EngineSeed != seed {
		return status.Error(codes.FailedPrecondition, "request_id already used with a different engine_seed")
	}
	return nil
}

// validateOrderParams 校验订单与本次请求是否完全一致。
// pool_id 同时决定玩法 mode，因此 mode 不一致也视为串单。
func validateOrderParams(order *store.Order, userID, poolID int64, count int32, method trade.PaymentMethod, userCouponID int64, useLoyaltyOffset bool) error {
	expectedMode := store.ModeGashapon
	if isInfinitePool(poolID) {
		expectedMode = store.ModeInfinite
	}
	if order.UserID != userID || order.PoolID != poolID || order.Count != count ||
		order.PaymentMethod != int32(method) || order.Mode != expectedMode ||
		order.UserCouponID != userCouponID || order.UseLoyaltyOffset != useLoyaltyOffset {
		return status.Error(codes.FailedPrecondition, "request_id already used with different parameters")
	}
	return nil
}

// run 是可重入的吉祥赏钱包购买状态机。
//
// 订单状态推进：
//
//	0 CREATED  -> 定价 -> 资格校验 -> 风控 -> Gacha.Reserve -> 1 RESERVED
//	1 RESERVED -> Assets.Hold  现金            -> 2 PAYING
//	2 PAYING   -> Gacha.Draw  占库存/出奖      -> 4 DRAWN
//	4 DRAWN    -> Assets.CaptureHold -> trade Grant -> 5 GRANTED
//
// 每一步都按 request_id 幂等：
//   - Reserve/Hold/Draw/Capture 在各自服务内用 request_id 去重；
//   - 超时或进程崩溃后，用同一个 request_id 重新调用会从当前订单状态继续；
//   - 中间状态不逐段落库，只在成功/最终失败时写一次订单状态，减少事务次数。
func (l *BuyLogic) run(order *store.Order) (*trade.BuyResponse, error) {
	ctx, err := l.detachedContext()
	if err != nil {
		return nil, err
	}
	// from 记录进入状态机前的状态，用于 order_state_logs 审计。
	from := order.OrderStatus

	// 只有这些状态允许继续推进；FAILED/GRANTED/CLOSED 等直接返回已有结果。
	if !canContinueBuy(order.OrderStatus) {
		return l.response(order)
	}

	var gOrder *gacha.Order
	if order.OrderStatus == store.OrderStatusCreated {
		if err := l.prepareOrder(ctx, order); err != nil {
			return nil, err
		}
	}
	if order.OrderStatus == store.OrderStatusReserved {
		if err := l.holdWallet(ctx, order); err != nil {
			return nil, err
		}
	}
	if order.OrderStatus == store.OrderStatusPaying {
		gOrder, err = l.drawOrder(ctx, order)
		if err != nil {
			return nil, err
		}
	}
	if order.OrderStatus == store.OrderStatusDrawn {
		if err := l.settleOrder(ctx, order, from); err != nil {
			return nil, err
		}
	}
	return l.responseWith(order, gOrder)
}

// canContinueBuy 判断订单状态是否允许继续推进状态机。
func canContinueBuy(status int32) bool {
	switch status {
	case store.OrderStatusCreated,
		store.OrderStatusReserved,
		store.OrderStatusPaying,
		store.OrderStatusDrawn:
		return true
	default:
		return false
	}
}

// detachedContext 返回不受客户端取消影响的下游调用上下文。
func (l *BuyLogic) detachedContext() (context.Context, error) {
	tenant, err := tenantID(l.ctx)
	if err != nil {
		return nil, err
	}
	return tenantctx.Outgoing(context.WithoutCancel(l.ctx), tenant), nil
}

// prepareOrder 按 server_v2 的顺序推进：定价 -> 资格 -> 风控 -> 营销报价 -> 库存预占。
// 风控使用赏池报价金额，因此不需要先 Reserve 库存。
func (l *BuyLogic) prepareOrder(ctx context.Context, order *store.Order) error {
	facts := factsFromJSON(order.EligibilityFactsJSON)
	pool, err := loadGashaponPool(ctx, l.svcCtx, order)
	if err != nil {
		if isDefinite(err) {
			_ = l.fail(ctx, order, "quote pool failed")
		}
		return err
	}
	amount := pool.PriceFen * int64(order.Count)
	order.GrossFen = amount
	if err := l.checkEligibility(ctx, order, pool, facts); err != nil {
		return err
	}
	if err := l.checkRisk(ctx, order, amount); err != nil {
		return err
	}
	if amount > 0 {
		if _, err := ensureMarketingQuote(ctx, l.svcCtx, order, amount); err != nil {
			if isDefinite(err) {
				_ = l.fail(ctx, order, "promotion quote failed")
			}
			return err
		}
	} else {
		order.AmountFen = 0
	}
	if err := l.reserveStock(ctx, order, amount); err != nil {
		return err
	}
	// 内存状态推进到 RESERVED；不落库，依赖下游幂等和订单最终状态。
	order.OrderStatus, order.PaymentStatus = store.OrderStatusReserved, store.PaymentStatusPaying
	return nil
}

// loadGashaponPool 读取已发布赏池，供定价、资格绑定和库存预占共用。
func loadGashaponPool(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order) (*gacha.Pool, error) {
	resp, err := svcCtx.Gacha.GetPool(ctx, &gacha.GetPoolRequest{PoolId: order.PoolID})
	if err != nil {
		return nil, err
	}
	if resp.Pool == nil {
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	if resp.Pool.Status != gacha.PoolStatus_POOL_STATUS_LIVE {
		return nil, status.Error(codes.FailedPrecondition, "pool is not live")
	}
	return resp.Pool, nil
}

// checkEligibility 只做准入判断，不扣库存、不扣钱。
func (l *BuyLogic) checkEligibility(ctx context.Context, order *store.Order, pool *gacha.Pool, facts map[string]storedFact) error {
	if err := evaluateDrawEligibility(ctx, l.svcCtx, order, pool.EligibilityConfigured, gashaponBindings(pool), facts); err != nil {
		// 网络超时等不确定错误保留 CREATED，重试时继续评估；只有确定拒绝才置失败。
		if isPolicyRejected(err) {
			_ = l.fail(ctx, order, "eligibility check failed")
		}
		return err
	}
	return nil
}

// reserveStock 让 gacha 选桶并预占库存，同时校验服务端金额没有变化。
func (l *BuyLogic) reserveStock(ctx context.Context, order *store.Order, expectedAmount int64) error {
	reserve, err := l.svcCtx.Gacha.Reserve(ctx, &gacha.ReserveRequest{
		RequestId:     order.RequestID,
		PoolId:        order.PoolID,
		UserId:        order.UserID,
		Count:         order.Count,
		PaymentMethod: gacha.PaymentMethod(order.PaymentMethod),
		ExpireAt:      order.ExpireAt.Unix(),
		EngineSeed:    order.EngineSeed,
	})
	if err != nil {
		// 只有“确定失败”才把订单置失败；网络超时等不确定错误保留 CREATED，
		// 让同一个 request_id 重试时继续查/继续预占。
		if isDefinite(err) {
			_ = l.fail(ctx, order, "reserve failed")
		}
		return err
	}
	if reserve.Order == nil {
		_ = l.fail(ctx, order, "reserve returned empty order")
		return status.Error(codes.Internal, "reserve returned empty order")
	}
	if reserve.Order.AmountFen != expectedAmount {
		// 报价后赏池价格发生变化，不能继续用旧金额风控；释放预占并失败，要求换新请求重试。
		if abortErr := l.abort(ctx, order, "pool price changed"); abortErr != nil {
			return abortErr
		}
		return status.Error(codes.Aborted, "pool price changed, retry with a new request_id")
	}
	// 应付金额以营销报价为准；库存金额仅用于校验发布价，不能覆盖优惠后的订单金额。
	return nil
}

// checkRisk 在拿到服务端金额后执行风控；命中时置失败。
func (l *BuyLogic) checkRisk(ctx context.Context, order *store.Order, amountFen int64) error {
	if err := evaluateDrawRisk(ctx, l.svcCtx, order, amountFen); err != nil {
		// 命中风控是确定失败；此时尚未预占库存，直接置失败即可。
		if isPolicyRejected(err) {
			_ = l.fail(ctx, order, "risk check failed")
		}
		return err
	}
	return nil
}

// holdWallet 冻结钱包余额：现金和积分分别冻结，金额来自已锁定的营销报价。
func (l *BuyLogic) holdWallet(ctx context.Context, order *store.Order) error {
	cashFen := order.CashFen
	if order.QuoteToken == "" {
		// 兼容升级前的无报价订单。
		cashFen = order.AmountFen
	}
	if cashFen > 0 {
		if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
			RequestId: order.RequestID, UserId: order.UserID, WalletKind: assets.WalletKind_WALLET_KIND_CASH,
			AmountFen: cashFen, BizType: "trade", BizId: order.RequestID,
		}); err != nil {
			// 余额不足等确定失败：释放桶预占并置订单 FAILED；
			// 网络超时等不确定错误保留状态，等待重试。
			if isDefinite(err) {
				if abortErr := l.abort(ctx, order, "wallet hold failed"); abortErr != nil {
					return abortErr
				}
			}
			return err
		}
	}
	if order.LoyaltyPointsDebit > 0 {
		if _, err := l.svcCtx.Assets.Hold(ctx, &assets.HoldRequest{
			RequestId: LoyaltyHoldID(order.RequestID), UserId: order.UserID,
			WalletKind: assets.WalletKind_WALLET_KIND_FORTUNE, AmountFen: order.LoyaltyPointsDebit,
			BizType: "trade_loyalty", BizId: order.RequestID,
		}); err != nil {
			if isDefinite(err) {
				if abortErr := l.abort(ctx, order, "loyalty hold failed"); abortErr != nil {
					return abortErr
				}
			}
			return err
		}
	}
	order.OrderStatus = store.OrderStatusPaying
	return nil
}

// drawOrder 调 gacha 开奖，并由 gacha 落 gashapon_orders(DRAWN)。
func (l *BuyLogic) drawOrder(ctx context.Context, order *store.Order) (*gacha.Order, error) {
	drawn, err := l.svcCtx.Gacha.Draw(ctx, &gacha.DrawRequest{RequestId: order.RequestID, UserId: order.UserID})
	if err != nil {
		if isDefinite(err) {
			if abortErr := l.abort(ctx, order, "draw failed"); abortErr != nil {
				return nil, abortErr
			}
		}
		return nil, err
	}
	order.OrderStatus = store.OrderStatusDrawn
	return drawn.Order, nil
}

// settleOrder 在开奖后扣款、提交营销报价并写 trade 订单终态。
func (l *BuyLogic) settleOrder(ctx context.Context, order *store.Order, from int32) error {
	cashFen := order.CashFen
	if order.QuoteToken == "" {
		// 兼容升级前的无报价订单。
		cashFen = order.AmountFen
	}
	if cashFen > 0 {
		if err := l.capture(ctx, order.RequestID); err != nil {
			// 奖品已经产生，不能回滚。下一次同 request_id 查询会继续 capture。
			l.Logger.Errorf("capture failed request_id=%s: %v", order.RequestID, err)
			return nil
		}
	}
	if order.LoyaltyPointsDebit > 0 {
		if err := l.capture(ctx, LoyaltyHoldID(order.RequestID)); err != nil {
			l.Logger.Errorf("loyalty capture failed request_id=%s: %v", order.RequestID, err)
			return nil
		}
	}
	if err := commitMarketingQuote(ctx, l.svcCtx, order.QuoteToken); err != nil {
		// 奖品已产生，保留 DRAWN，等待同 request_id 重试提交报价。
		l.Logger.Errorf("commit quote failed request_id=%s: %v", order.RequestID, err)
		return nil
	}
	// 写订单终态 + order_state_logs；Grant 内部是事务，失败可安全重试。
	if err := l.svcCtx.Store.Grant(ctx, order.RequestID, order.AmountFen, from); err != nil {
		return mapError(l.ctx, err)
	}
	order.OrderStatus, order.PaymentStatus = store.OrderStatusGranted, store.PaymentStatusPaid
	return nil
}

// abort 是 Draw 之前的业务补偿：
//  1. 释放现金和积分冻结（可能还没 Hold，所以 NotFound/FailedPrecondition 视为已释放）；
//  2. 释放营销报价，恢复券/积分；
//  3. 释放赏池桶预占；
//  4. 把 trade 订单置 FAILED。
//
// 任意释放步骤遇到不确定错误就直接返回，保留当前订单状态，等待同一个 request_id 重试；
// 这样不会出现“钱已退但桶没退”或“桶已退但订单仍成功”的不可恢复状态。
func (l *BuyLogic) abort(ctx context.Context, order *store.Order, reason string) error {
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: order.RequestID, Reason: reason}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		// 释放失败时保持当前状态，等待重试，避免留下冻结资金。
		return err
	}
	if _, err := l.svcCtx.Assets.ReleaseHold(ctx, &assets.ReleaseHoldRequest{RequestId: LoyaltyHoldID(order.RequestID), Reason: reason}); err != nil && status.Code(err) != codes.NotFound && status.Code(err) != codes.FailedPrecondition {
		return err
	}
	if err := releaseMarketingQuote(ctx, l.svcCtx, order.RequestID, order.QuoteToken); err != nil {
		return err
	}
	order.QuoteToken = ""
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
	ctx, err := l.detachedContext()
	if err != nil {
		return nil, err
	}
	g, _ := l.svcCtx.Gacha.GetOrder(ctx, &gacha.GetOrderRequest{RequestId: order.RequestID, UserId: order.UserID})
	var gOrder *gacha.Order
	if g != nil {
		gOrder = g.Order
	}
	return l.responseWith(order, gOrder)
}

func (l *BuyLogic) responseWith(order *store.Order, gOrder *gacha.Order) (*trade.BuyResponse, error) {
	if gOrder == nil && store.IsOrderDrawnOrGranted(order.OrderStatus) {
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

func requestHash(userID, poolID int64, count, method int32, userCouponID int64, useLoyaltyOffset bool) string {
	return fmt.Sprintf("%d:%d:%d:%d:%d:%t", userID, poolID, count, method, userCouponID, useLoyaltyOffset)
}
