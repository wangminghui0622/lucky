package logic

import (
	"context"
	"errors"

	"lucky/apps/assets/assets"
	"lucky/apps/gacha/gacha"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return id, nil
}

func mapError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	logx.WithContext(ctx).Errorf("trade: %v", err)
	if _, ok := status.FromError(err); ok {
		return err
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "order not found")
	case errors.Is(err, store.ErrInvalidTransition):
		return status.Error(codes.FailedPrecondition, "invalid order state transition")
	case errors.Is(err, store.ErrConflict):
		return status.Error(codes.FailedPrecondition, "order state conflict")
	case errors.Is(err, store.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, "tenant_id missing")
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func toPaymentInfo(p *assets.PaymentOrder) *trade.PaymentInfo {
	if p == nil {
		return nil
	}
	return &trade.PaymentInfo{
		Method:    trade.PaymentMethod(p.Method),
		Provider:  p.Provider,
		PayUrl:    p.PayUrl,
		ExpireAt:  p.ExpireAt,
		PayParams: p.PayParams,
	}
}

// toProtoPaymentStatus 把数据库 0 基支付状态转换为 trade.proto 的 1 基枚举。
func toProtoPaymentStatus(status int32) trade.PaymentStatus {
	return trade.PaymentStatus(status + 1)
}

// toProtoOrderStatus 把数据库 0 基订单状态转换为 trade.proto 的 1 基枚举。
func toProtoOrderStatus(status int32) trade.OrderStatus {
	return trade.OrderStatus(status + 1)
}

func toTradeOrder(o *store.Order) *trade.Order {
	if o == nil {
		return nil
	}
	return &trade.Order{
		RequestId: o.RequestID, UserId: o.UserID, PoolId: o.PoolID, Count: o.Count,
		AmountFen: o.AmountFen, GrossFen: o.GrossFen, CouponDiscountFen: o.CouponDiscountFen,
		CouponNo: o.CouponNo, LoyaltyPointsDebit: o.LoyaltyPointsDebit, LoyaltyFen: o.LoyaltyFen,
		PayableFen: o.PayableFen, CashFen: o.CashFen,
		PaymentMethod: trade.PaymentMethod(o.PaymentMethod),
		PaymentStatus: toProtoPaymentStatus(o.PaymentStatus),
		OrderStatus:   toProtoOrderStatus(o.OrderStatus),
		PaymentId:     o.PaymentID, ExpireAt: o.ExpireAt.Unix(),
		CreatedAt: o.CreatedAt.Unix(), UpdatedAt: o.UpdatedAt.Unix(),
	}
}

func toOrder(o *store.Order, g *gacha.Order) *trade.Order {
	out := toTradeOrder(o)
	if out == nil {
		return nil
	}
	if g != nil {
		out.TicketStart = g.TicketStart
		out.TicketEnd = g.TicketEnd
		out.BucketNo = g.BucketNo
		out.RemainingTickets = g.RemainingTickets
		for _, a := range g.Awards {
			out.Prizes = append(out.Prizes, &trade.PrizeResult{
				PrizeIndex: a.PrizeIndex, Unit: a.Unit, Name: a.Name, Grade: a.Grade,
				SpecialKind: int32(a.SpecialKind), PrizeKind: int32(a.PrizeKind),
				CashFen: a.CashFen, PointsAmount: a.PointsAmount,
				CouponTemplateNo: a.CouponTemplateNo, SkuId: a.SkuId,
			})
		}
	}
	return out
}
