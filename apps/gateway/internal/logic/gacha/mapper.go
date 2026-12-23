package gacha

import (
	"context"
	"encoding/json"
	"fmt"
	"strconv"

	"lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/pagination"
	"lucky/pkg/utils/tenantctx"
	"lucky/pkg/utils/userctx"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// normalizePage 统一归一化页码/每页条数，负数或 0 使用 fallback。
func normalizePage(page, size, fallback int) (int, int) {
	return pagination.NormalizeInt(page, size, fallback)
}

func pageToken(page, size int) string {
	if page <= 1 {
		return ""
	}
	return strconv.Itoa((page - 1) * size)
}

func currentUser(ctx context.Context) (int64, error) {
	userID, ok := userctx.FromContext(ctx)
	if !ok {
		return 0, status.Error(codes.Unauthenticated, "unauthorized")
	}
	if _, err := tenantctx.FromContext(ctx); err != nil {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return userID, nil
}

func paymentMethod(method string) trade.PaymentMethod {
	switch method {
	case "ALIPAY":
		return trade.PaymentMethod_PAYMENT_METHOD_ALIPAY
	case "WECHAT":
		return trade.PaymentMethod_PAYMENT_METHOD_WECHAT
	case "BANK_CARD":
		return trade.PaymentMethod_PAYMENT_METHOD_BANK_CARD
	default:
		return trade.PaymentMethod_PAYMENT_METHOD_WALLET
	}
}

func paymentMethodName(method trade.PaymentMethod) string {
	switch method {
	case trade.PaymentMethod_PAYMENT_METHOD_ALIPAY:
		return "ALIPAY"
	case trade.PaymentMethod_PAYMENT_METHOD_WECHAT:
		return "WECHAT"
	case trade.PaymentMethod_PAYMENT_METHOD_BANK_CARD:
		return "BANK_CARD"
	default:
		return "WALLET"
	}
}

func orderStatus(status trade.OrderStatus) string {
	switch status {
	case trade.OrderStatus_ORDER_STATUS_GRANTED:
		return "success"
	case trade.OrderStatus_ORDER_STATUS_CLOSED,
		trade.OrderStatus_ORDER_STATUS_EXPIRED,
		trade.OrderStatus_ORDER_STATUS_FAILED:
		return "failed"
	case trade.OrderStatus_ORDER_STATUS_REFUNDED:
		return "refunded"
	default:
		return "pending"
	}
}

func toBuyResp(order *trade.Order, payment *trade.PaymentInfo) *types.BuyResp {
	if order == nil {
		return nil
	}
	resp := &types.BuyResp{
		RequestId:          order.RequestId,
		PoolId:             order.PoolId,
		Status:             orderStatus(order.OrderStatus),
		PaymentMethod:      paymentMethodName(order.PaymentMethod),
		Count:              order.Count,
		AmountFen:          order.AmountFen,
		GrossFen:           order.GrossFen,
		CouponDiscountFen:  order.CouponDiscountFen,
		CouponNo:           order.CouponNo,
		LoyaltyPointsDebit: order.LoyaltyPointsDebit,
		LoyaltyFen:         order.LoyaltyFen,
		PayableFen:         order.PayableFen,
		CashFen:            order.CashFen,
		PaymentId:          order.PaymentId,
		TicketStart:        order.TicketStart,
		TicketEnd:          order.TicketEnd,
		BucketNo:           order.BucketNo,
		RemainingTickets:   order.RemainingTickets,
		ExpireAt:           order.ExpireAt,
		CreatedAt:          order.CreatedAt,
		Prizes:             make([]types.PrizeResult, 0, len(order.Prizes)),
	}
	if resp.Status == "pending" {
		resp.RetryAfterMs = 1000
	}
	for _, prize := range order.Prizes {
		resp.Prizes = append(resp.Prizes, prizeResult(prize))
	}
	if payment != nil {
		resp.Payment = &types.PaymentInfo{
			Method:    paymentMethodName(payment.Method),
			Provider:  payment.Provider,
			PayUrl:    payment.PayUrl,
			PayParams: payment.PayParams,
			ExpireAt:  payment.ExpireAt,
		}
		resp.PayParams = payment.PayParams
	}
	return resp
}

func prizeResult(p *trade.PrizeResult) types.PrizeResult {
	return types.PrizeResult{
		PrizeIndex:       p.PrizeIndex,
		Unit:             p.Unit,
		Name:             p.Name,
		Grade:            p.Grade,
		SpecialKind:      specialKindName(p.SpecialKind),
		PrizeKind:        prizeKindName(p.PrizeKind),
		CashFen:          p.CashFen,
		PointsAmount:     p.PointsAmount,
		CouponTemplateNo: p.CouponTemplateNo,
		SkuId:            p.SkuId,
	}
}

func specialKindName(kind int32) string {
	switch gacha.SpecialKind(kind) {
	case gacha.SpecialKind_SPECIAL_KIND_LAST:
		return "LAST"
	case gacha.SpecialKind_SPECIAL_KIND_LUCKY:
		return "LUCKY"
	case gacha.SpecialKind_SPECIAL_KIND_MVP:
		return "MVP"
	default:
		return ""
	}
}

func prizeKindName(kind int32) string {
	switch gacha.PrizeKind(kind) {
	case gacha.PrizeKind_PRIZE_KIND_CASH:
		return "CASH"
	case gacha.PrizeKind_PRIZE_KIND_POINTS:
		return "POINTS"
	case gacha.PrizeKind_PRIZE_KIND_COUPON:
		return "COUPON"
	case gacha.PrizeKind_PRIZE_KIND_GOODS:
		return "GOODS"
	case gacha.PrizeKind(5):
		return "BOX"
	default:
		return ""
	}
}

func poolStatus(status gacha.PoolStatus) string {
	switch status {
	case gacha.PoolStatus_POOL_STATUS_LIVE:
		return "LIVE"
	case gacha.PoolStatus_POOL_STATUS_SOLD_OUT:
		return "SOLD_OUT"
	case gacha.PoolStatus_POOL_STATUS_SETTLED:
		return "SETTLED"
	case gacha.PoolStatus_POOL_STATUS_VOID:
		return "VOID"
	default:
		return "DRAFT"
	}
}

func poolItem(pool *gacha.Pool) types.PoolItem {
	return types.PoolItem{
		PoolId:           pool.Id,
		Name:             pool.Name,
		Status:           poolStatus(pool.Status),
		TotalTickets:     pool.TotalTickets,
		PriceFen:         pool.PriceFen,
		BucketCount:      pool.BucketCount,
		RemainingTickets: pool.RemainingTickets,
		SoldOut:          pool.RemainingTickets <= 0,
		Version:          pool.Version,
		PublishedAt:      pool.PublishedAt,
		CoverImage:       poolCoverImage(pool.ConfigJson),
	}
}

func poolCoverImage(configJSON string) string {
	if configJSON == "" {
		return ""
	}
	var config struct {
		CoverImage string `json:"coverImage"`
		CoverThumb string `json:"coverThumb"`
	}
	if json.Unmarshal([]byte(configJSON), &config) != nil {
		return ""
	}
	if config.CoverImage != "" {
		return config.CoverImage
	}
	return config.CoverThumb
}

func toPoolDetail(pool *gacha.Pool) *types.PoolDetailResp {
	resp := &types.PoolDetailResp{
		PoolId:           pool.Id,
		Name:             pool.Name,
		Status:           poolStatus(pool.Status),
		TotalTickets:     pool.TotalTickets,
		PriceFen:         pool.PriceFen,
		BucketCount:      pool.BucketCount,
		RemainingTickets: pool.RemainingTickets,
		SoldOut:          pool.RemainingTickets <= 0,
		Version:          pool.Version,
		PublishedAt:      pool.PublishedAt,
		CoverImage:       poolCoverImage(pool.ConfigJson),
		Prizes:           make([]types.PrizeItem, 0, len(pool.Prizes)),
	}
	for _, prize := range pool.Prizes {
		kind := prizeKindName(int32(prize.PrizeKind))
		resp.Prizes = append(resp.Prizes, types.PrizeItem{
			PrizeIndex:       prize.PrizeIndex,
			Name:             prize.Name,
			Grade:            prize.Grade,
			Weight:           prize.Weight,
			Quantity:         prize.Quantity,
			Remaining:        prize.Remaining,
			IsPrize:          kind != "",
			PrizeKind:        kind,
			CashFen:          prize.CashFen,
			PointsAmount:     prize.PointsAmount,
			CouponTemplateNo: prize.CouponTemplateNo,
			SkuId:            prize.SkuId,
			ImageUrl:         prize.ImageUrl,
			SpecialKind:      specialKindName(int32(prize.SpecialKind)),
			StageOrder:       prize.StageOrder,
			TargetValue:      prize.TargetValue,
		})
	}
	return resp
}

func toWarehouseItem(item *gacha.WarehouseItem) types.WarehouseItem {
	if item == nil {
		return types.WarehouseItem{DropItems: []types.BoxDropItem{}}
	}
	id := strconv.FormatInt(item.Id, 10)
	out := types.WarehouseItem{
		Id: id, AssetId: id, UserId: item.UserId, ItemType: int32(item.ItemType),
		PoolId: item.PoolId, BoxTemplateId: item.BoxTemplateId,
		Name: item.Name, ImageUrl: item.ImageUrl, Quantity: item.Quantity,
		Status: int32(item.Status), ExpiresAt: item.ExpiresAt, CreatedAt: item.CreatedAt,
		DropItems: make([]types.BoxDropItem, 0, len(item.DropItems)),
	}
	for _, d := range item.DropItems {
		out.DropItems = append(out.DropItems, types.BoxDropItem{
			ItemNo: d.ItemNo, SkuId: d.SkuId, Name: d.Name, ImageUrl: d.ImageUrl,
			Weight: d.Weight, Probability: d.Probability, Quantity: d.Quantity, Remaining: d.Remaining,
		})
	}
	return out
}

func toBoxOpenRecord(r *gacha.BoxOpenRecord) types.BoxOpenRecord {
	return types.BoxOpenRecord{
		Id: r.Id, BoxItemId: r.BoxItemId, RequestId: r.RequestId,
		ItemNo: r.ItemNo, SkuId: r.SkuId, Name: r.Name, CreatedAt: r.CreatedAt, ResultItemId: r.ResultItemId,
	}
}

func toRecord(o *gacha.Order) types.RecordItem {
	item := types.RecordItem{
		RequestId:     o.RequestId,
		PoolId:        o.PoolId,
		UserId:        o.UserId,
		Count:         o.Count,
		AmountFen:     o.AmountFen,
		PaymentMethod: paymentMethodName(trade.PaymentMethod(o.PaymentMethod)),
		BucketNo:      o.BucketNo,
		TicketStart:   o.TicketStart,
		TicketEnd:     o.TicketEnd,
		CreatedAt:     o.CreatedAt,
	}
	for _, prize := range o.Awards {
		item.Prizes = append(item.Prizes, types.PrizeResult{
			PrizeIndex:       prize.PrizeIndex,
			Unit:             prize.Unit,
			Name:             prize.Name,
			Grade:            prize.Grade,
			SpecialKind:      specialKindName(int32(prize.SpecialKind)),
			PrizeKind:        prizeKindName(int32(prize.PrizeKind)),
			CashFen:          prize.CashFen,
			PointsAmount:     prize.PointsAmount,
			CouponTemplateNo: prize.CouponTemplateNo,
			SkuId:            prize.SkuId,
		})
	}
	return item
}

func infinitePoolStatus(status infinitepb.PoolStatus) string {
	switch status {
	case infinitepb.PoolStatus_POOL_STATUS_LIVE:
		return "LIVE"
	case infinitepb.PoolStatus_POOL_STATUS_OFFLINE:
		return "OFFLINE"
	case infinitepb.PoolStatus_POOL_STATUS_VOID:
		return "VOID"
	default:
		return "DRAFT"
	}
}

func infiniteStockMode(mode infinitepb.StockMode) string {
	if mode == infinitepb.StockMode_STOCK_MODE_UNLIMITED {
		return "UNLIMITED"
	}
	return "FINITE"
}

func infiniteOrderStatus(status infinitepb.OrderStatus) string {
	switch status {
	case infinitepb.OrderStatus_ORDER_STATUS_DRAWN, infinitepb.OrderStatus_ORDER_STATUS_GRANTED:
		return "success"
	case infinitepb.OrderStatus_ORDER_STATUS_CLOSED,
		infinitepb.OrderStatus_ORDER_STATUS_EXPIRED,
		infinitepb.OrderStatus_ORDER_STATUS_FAILED:
		return "failed"
	case infinitepb.OrderStatus_ORDER_STATUS_REFUNDED:
		return "refunded"
	default:
		return "pending"
	}
}

func toInfinitePoolItem(pool *infinitepb.Pool) types.InfinitePoolItem {
	return types.InfinitePoolItem{
		PoolId: pool.Id, Name: pool.Name, Status: infinitePoolStatus(pool.Status),
		PriceFen: pool.PriceFen, ConfigJson: pool.ConfigJson, Version: pool.Version,
		PublishedAt: pool.PublishedAt,
	}
}

func toInfinitePoolDetail(pool *infinitepb.Pool) *types.InfinitePoolDetailResp {
	out := &types.InfinitePoolDetailResp{
		PoolId: pool.Id, Name: pool.Name, Status: infinitePoolStatus(pool.Status),
		PriceFen: pool.PriceFen, ConfigJson: pool.ConfigJson, Version: pool.Version,
		PublishedAt: pool.PublishedAt,
		Groups:      make([]types.InfinitePrizeGroup, 0, len(pool.Groups)),
		Prizes:      make([]types.InfinitePrize, 0, len(pool.Prizes)),
	}
	var totalWeight int64
	for _, prize := range pool.Prizes {
		if prize.Weight > 0 {
			totalWeight += int64(prize.Weight)
		}
	}
	for _, group := range pool.Groups {
		out.Groups = append(out.Groups, types.InfinitePrizeGroup{
			GroupCode: group.GroupCode, Name: group.Name, Weight: group.Weight,
			Probability: group.Probability, SortOrder: group.SortOrder,
		})
	}
	for _, prize := range pool.Prizes {
		probability := prize.Probability
		groupProbability := prize.GroupProbability
		if probability == "" && totalWeight > 0 && prize.Weight > 0 {
			probability = fmt.Sprintf("%.2f%%", float64(prize.Weight)*100/float64(totalWeight))
		}
		out.Prizes = append(out.Prizes, types.InfinitePrize{
			PrizeIndex: prize.PrizeIndex, Name: prize.Name, Grade: prize.Grade, Weight: prize.Weight,
			StockMode: infiniteStockMode(prize.StockMode), Quantity: prize.Quantity,
			Remaining: prize.Remaining,
			PrizeKind: prizeKindName(int32(prize.PrizeKind)), CashFen: prize.CashFen,
			PointsAmount: prize.PointsAmount, CouponTemplateNo: prize.CouponTemplateNo,
			ImageUrl: prize.ImageUrl, SkuId: prize.SkuId, BoxTemplateId: prize.BoxTemplateId, GroupCode: prize.GroupCode,
			Probability: probability, GroupProbability: groupProbability,
		})
	}
	return out
}

func toInfiniteRecord(order *infinitepb.Order) types.InfiniteRecordItem {
	out := types.InfiniteRecordItem{
		RequestId: order.RequestId, PoolId: order.PoolId, UserId: order.UserId, Count: order.Count,
		AmountFen: order.AmountFen, PaymentMethod: paymentMethodName(trade.PaymentMethod(order.PaymentMethod)),
		Status: infiniteOrderStatus(order.Status), CreatedAt: order.CreatedAt,
	}
	for _, award := range order.Awards {
		out.Awards = append(out.Awards, types.PrizeResult{
			PrizeIndex: award.PrizeIndex, Unit: award.Unit, Name: award.Name, Grade: award.Grade,
			PrizeKind: prizeKindName(int32(award.PrizeKind)), CashFen: award.CashFen,
			PointsAmount: award.PointsAmount, CouponTemplateNo: award.CouponTemplateNo, SkuId: award.SkuId,
		})
	}
	return out
}
