package gacha

import (
	"context"
	"fmt"
	"strings"

	"lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/trade/trade"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CompatLogic struct {
	logx.Logger
	ctx       context.Context
	svcCtx    *svc.ServiceContext
	poolNames map[int64]string
}

func NewCompatLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CompatLogic {
	return &CompatLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx, poolNames: map[int64]string{}}
}

func (l *CompatLogic) poolName(poolID int64) string {
	if name, ok := l.poolNames[poolID]; ok {
		return name
	}
	name := fmt.Sprintf("赏池 %d", poolID)
	if resp, err := l.svcCtx.GachaRpc.GetPool(l.ctx, &gacha.GetPoolRequest{PoolId: poolID}); err == nil && resp.Pool != nil {
		name = resp.Pool.Name
	}
	l.poolNames[poolID] = name
	return name
}

func awardIsPrize(name string, kind gacha.PrizeKind) bool {
	if kind != gacha.PrizeKind_PRIZE_KIND_NONE {
		return true
	}
	trimmed := strings.TrimSpace(name)
	return trimmed != "" && trimmed != "NONE" && trimmed != "谢谢参与" && trimmed != "未中奖"
}

func priceYuan(fen int64) string {
	return fmt.Sprintf("%.2f", float64(fen)/100)
}

func compatPrizeKind(kind gacha.PrizeKind) int32 {
	switch kind {
	case gacha.PrizeKind_PRIZE_KIND_CASH:
		return 1
	case gacha.PrizeKind_PRIZE_KIND_POINTS:
		return 2
	case gacha.PrizeKind_PRIZE_KIND_COUPON:
		return 3
	case gacha.PrizeKind_PRIZE_KIND_GOODS:
		// mini-app 的 DigPrizeItem 注释约定 5=GOODS
		return 5
	default:
		return int32(kind)
	}
}

func (l *CompatLogic) PlayPools(mode string) (*types.PlayPoolListResp, error) {
	out := &types.PlayPoolListResp{Items: []types.PlayPoolItem{}}
	switch mode {
	case "", "gashapon":
		resp, err := l.svcCtx.GachaRpc.ListPools(l.ctx, &gacha.ListPoolsRequest{PageSize: 100})
		if err != nil {
			return nil, err
		}
		for _, pool := range resp.Pools {
			if pool.Status != gacha.PoolStatus_POOL_STATUS_LIVE {
				continue
			}
			out.Items = append(out.Items, types.PlayPoolItem{
				PoolId: pool.Id, Mode: "gashapon", Name: pool.Name, Status: 1, PublishedAt: pool.PublishedAt,
			})
		}
	case "infinite":
		resp, err := l.svcCtx.GachaRpc.Infinite().ListPools(l.ctx, &infinitepb.ListPoolsRequest{PageSize: 100})
		if err != nil {
			return nil, err
		}
		for _, pool := range resp.Pools {
			if pool.Status != infinitepb.PoolStatus_POOL_STATUS_LIVE {
				continue
			}
			out.Items = append(out.Items, types.PlayPoolItem{
				PoolId: pool.Id, Mode: "infinite", Name: pool.Name, Status: 1, PublishedAt: pool.PublishedAt,
			})
		}
	}
	return out, nil
}

func (l *CompatLogic) GashaponDetail(configID int64) (*types.GashaponDetailResp, error) {
	resp, err := l.svcCtx.GachaRpc.GetPool(l.ctx, &gacha.GetPoolRequest{PoolId: configID})
	if err != nil {
		return nil, err
	}
	pool := resp.Pool
	if pool == nil {
		return nil, nil
	}
	status := int32(2)
	if pool.Status == gacha.PoolStatus_POOL_STATUS_LIVE || pool.Status == gacha.PoolStatus_POOL_STATUS_SOLD_OUT {
		status = 1
	}
	participants := pool.TotalTickets - pool.RemainingTickets
	if participants < 0 {
		participants = 0
	}
	out := &types.GashaponDetailResp{
		ConfigId: pool.Id, Name: pool.Name, Price: priceYuan(pool.PriceFen),
		RemainingTickets: pool.RemainingTickets, TotalTickets: pool.TotalTickets,
		Participants: participants, Status: status,
		SpecialPrizes: []any{}, Prizes: []types.GashaponPrizeItem{},
	}
	for _, prize := range pool.Prizes {
		out.Prizes = append(out.Prizes, types.GashaponPrizeItem{
			PrizeIndex: prize.PrizeIndex, PrizeGrade: prize.Grade, Name: prize.Name,
			Quantity: prize.Quantity, Weight: prize.Weight, IsPrize: prize.IsPrize,
			Prize: types.CompatPrize{
				Kind: compatPrizeKind(prize.PrizeKind), Amount: priceYuan(prize.CashFen),
				Points: prize.PointsAmount, CouponTemplateNo: prize.CouponTemplateNo,
				SkuId: prize.SkuId,
			},
		})
	}
	return out, nil
}

func (l *CompatLogic) BoxList() (*types.CompatBoxListResp, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().ListPools(l.ctx, &infinitepb.ListPoolsRequest{PageSize: 100})
	if err != nil {
		return nil, err
	}
	out := &types.CompatBoxListResp{List: []types.CompatBoxItem{}}
	for _, pool := range resp.Pools {
		if pool.Status != infinitepb.PoolStatus_POOL_STATUS_LIVE {
			continue
		}
		out.List = append(out.List, types.CompatBoxItem{
			BoxId: pool.Id, BoxName: pool.Name, Price: priceYuan(pool.PriceFen),
			Description: "", SoldOut: false,
		})
	}
	return out, nil
}

func (l *CompatLogic) BoxDetail(boxID int64) (*types.CompatBoxDetailResp, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().GetPool(l.ctx, &infinitepb.GetPoolRequest{PoolId: boxID})
	if err != nil {
		return nil, err
	}
	pool := resp.Pool
	if pool == nil {
		return nil, nil
	}
	var totalWeight int64
	for _, prize := range pool.Prizes {
		if prize.Weight > 0 {
			totalWeight += int64(prize.Weight)
		}
	}
	out := &types.CompatBoxDetailResp{
		BoxId: pool.Id, BoxName: pool.Name, Price: priceYuan(pool.PriceFen),
		Description: "", SoldOut: false, Entries: []types.CompatPoolEntry{},
	}
	for _, prize := range pool.Prizes {
		probability := prize.Probability
		if probability == "" && totalWeight > 0 && prize.Weight > 0 {
			probability = fmt.Sprintf("%.2f%%", float64(prize.Weight)*100/float64(totalWeight))
		}
		out.Entries = append(out.Entries, types.CompatPoolEntry{
			EntryId: prize.PrizeIndex, Name: prize.Name, Weight: prize.Weight,
			Remaining: prize.Remaining, IsPrize: prize.IsPrize,
			Probability: probability, PrizeGrade: prize.Grade, CostFen: prize.CashFen,
		})
	}
	return out, nil
}

func (l *CompatLogic) RecentWins() *types.RollingRecentWinsResp {
	return &types.RollingRecentWinsResp{Wins: []any{}, HighValueThresholdFen: 0}
}

// Buy 兼容 mini-app 购买入口：内部走 trade.Buy，默认钱包支付。
func (l *CompatLogic) Buy(poolID int64, count int32, requestID string) (*types.CompatBuyResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if count <= 0 {
		count = 1
	}
	requestID = strings.TrimSpace(requestID)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.TradeRpc.Buy(l.ctx, &trade.BuyRequest{
		RequestId: requestID, UserId: userID, PoolId: poolID, Count: count,
		PaymentMethod: trade.PaymentMethod_PAYMENT_METHOD_WALLET,
	})
	if err != nil {
		return nil, err
	}
	if resp.Order == nil {
		return &types.CompatBuyResp{RequestId: requestID, Status: "pending"}, nil
	}
	return &types.CompatBuyResp{
		RequestId: resp.Order.RequestId, Status: orderStatus(resp.Order.OrderStatus),
		OrderNo: resp.Order.RequestId,
	}, nil
}

// Quote 兼容宝箱购买页报价：当前只返回原价，不参与券/积分抵扣。
func (l *CompatLogic) Quote(poolID int64) (*types.CompatQuoteResp, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().GetPool(l.ctx, &infinitepb.GetPoolRequest{PoolId: poolID})
	if err != nil {
		return nil, err
	}
	if resp.Pool == nil {
		return nil, status.Error(codes.NotFound, "宝箱不存在")
	}
	price := priceYuan(resp.Pool.PriceFen)
	return &types.CompatQuoteResp{
		Gross: price, CouponDiscount: "0.00", Loyalty: "0.00", Payable: price, Cash: price,
		LoyaltyBalance: "0.00", LoyaltyMax: "0.00",
	}, nil
}

func (l *CompatLogic) drawOrders(requestID string, page, pageSize int32) ([]*gacha.Order, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(requestID) != "" {
		resp, err := l.svcCtx.GachaRpc.GetOrder(l.ctx, &gacha.GetOrderRequest{
			RequestId: strings.TrimSpace(requestID), UserId: userID,
		})
		if err != nil {
			if status.Code(err) == codes.NotFound {
				return nil, nil
			}
			return nil, err
		}
		if resp.Order == nil {
			return nil, nil
		}
		return []*gacha.Order{resp.Order}, nil
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 10
	}
	resp, err := l.svcCtx.GachaRpc.ListRecords(l.ctx, &gacha.ListRecordsRequest{
		UserId: userID, PageSize: pageSize, PageToken: pageToken(int(page), int(pageSize)),
	})
	if err != nil {
		return nil, err
	}
	return resp.Records, nil
}

func (l *CompatLogic) DrawRecords(requestID string, page, pageSize int32) (*types.CompatDrawRecordsResp, error) {
	orders, err := l.drawOrders(requestID, page, pageSize)
	if err != nil {
		return nil, err
	}
	out := &types.CompatDrawRecordsResp{List: []types.CompatDrawRecordItem{}, Total: int64(len(orders))}
	for _, order := range orders {
		item := types.CompatDrawRecordItem{
			RecordId: order.TicketStart, RequestId: order.RequestId, BoxId: order.PoolId,
			BoxName: l.poolName(order.PoolId), Price: priceYuan(order.AmountFen),
			CreatedAt: order.CreatedAt, OrderNo: order.RequestId,
		}
		if len(order.Awards) > 0 {
			names := make([]string, 0, len(order.Awards))
			for _, award := range order.Awards {
				names = append(names, award.Name)
				if awardIsPrize(award.Name, award.PrizeKind) {
					item.IsPrize = true
					item.EntryName = award.Name
				}
			}
			if item.EntryName == "" {
				item.EntryName = names[0]
			}
		}
		out.List = append(out.List, item)
	}
	return out, nil
}

func (l *CompatLogic) GashaponRecords(requestID string, page, pageSize int32) (*types.CompatGashaponRecordsResp, error) {
	orders, err := l.drawOrders(requestID, page, pageSize)
	if err != nil {
		return nil, err
	}
	out := &types.CompatGashaponRecordsResp{Items: []types.CompatGashaponRecordItem{}, Total: int64(len(orders))}
	for _, order := range orders {
		price := order.AmountFen
		if order.Count > 0 {
			price = order.AmountFen / int64(order.Count)
		}
		recordStatus := int32(1)
		if order.Status == gacha.OrderStatus_ORDER_STATUS_GRANTED || len(order.Awards) > 0 {
			recordStatus = 2
		}
		item := types.CompatGashaponRecordItem{
			RecordId: order.TicketStart, RequestId: order.RequestId, ConfigId: order.PoolId,
			Count: order.Count, Price: priceYuan(price), Status: recordStatus, CreatedAt: order.CreatedAt,
			Entries: []types.CompatGashaponEntry{},
		}
		for _, award := range order.Awards {
			item.Entries = append(item.Entries, types.CompatGashaponEntry{
				Name: award.Name, IsPrize: awardIsPrize(award.Name, award.PrizeKind),
			})
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
