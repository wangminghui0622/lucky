package logic

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/store"
	"lucky/pkg/utils/poolconfig"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func unixPtr(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.Unix()
}

func toPool(p *store.Pool) *gacha.Pool {
	if p == nil {
		return nil
	}
	out := &gacha.Pool{
		Id:               p.ID,
		Name:             p.Name,
		Status:           gacha.PoolStatus(p.Status + 1),
		TotalTickets:     int32(p.TotalTickets),
		PriceFen:         p.PriceFen,
		BucketCount:      p.BucketCount,
		RemainingTickets: int32(p.RemainingTickets),
		Version:          p.Version,
		PublishedAt:      unixPtr(p.PublishedAt),
		CreatedAt:        p.CreatedAt.Unix(),
		UpdatedAt:        p.UpdatedAt.Unix(),
		ConfigJson:       p.ConfigJSON,
	}
	bindings, configured, err := poolconfig.ParseEligibilityBindings(p.ConfigJSON)
	if err != nil {
		logx.Errorf("gacha pool %d eligibility bindings: %v", p.ID, err)
	} else {
		out.EligibilityConfigured = configured
		for _, binding := range bindings {
			out.EligibilityBindings = append(out.EligibilityBindings, &gacha.EligibilityBinding{
				Scene: binding.Scene, PolicyId: binding.PolicyID, PolicyVersion: binding.PolicyVersion,
			})
		}
	}
	for _, prize := range p.Prizes {
		out.Prizes = append(out.Prizes, toPrize(prize))
	}
	return out
}

func toPrize(p store.Prize) *gacha.Prize {
	return &gacha.Prize{
		PrizeIndex:       p.PrizeIndex,
		Name:             p.Name,
		Grade:            p.Grade,
		Weight:           p.Weight,
		Quantity:         p.Quantity,
		Remaining:        p.Remaining,
		PrizeKind:        gacha.PrizeKind(p.PrizeKind),
		CashFen:          p.CashFen,
		PointsAmount:     p.PointsAmount,
		CouponTemplateNo: p.CouponTemplateNo,
		SkuId:            p.SkuID,
		ImageUrl:         p.ImageURL,
		SpecialKind:      gacha.SpecialKind(p.SpecialKind),
		StageOrder:       p.StageOrder,
		TargetValue:      p.TargetValue,
	}
}

func toOrder(o *store.Order) *gacha.Order {
	if o == nil {
		return nil
	}
	out := &gacha.Order{
		RequestId:        o.RequestID,
		PoolId:           o.PoolID,
		UserId:           o.UserID,
		Count:            o.Count,
		AmountFen:        o.AmountFen,
		PaymentMethod:    gacha.PaymentMethod(o.PaymentMethod),
		Status:           gacha.OrderStatus(o.Status + 1),
		TicketStart:      o.TicketStart,
		TicketEnd:        o.TicketEnd,
		BucketNo:         o.BucketNo,
		PaymentId:        o.PaymentID,
		ExpireAt:         unixPtr(o.ExpireAt),
		CreatedAt:        o.CreatedAt.Unix(),
		RemainingTickets: int32(o.RemainingTickets),
	}
	for _, award := range o.Awards {
		out.Awards = append(out.Awards, toAward(award))
	}
	return out
}

func toAward(a store.Award) *gacha.Award {
	return &gacha.Award{
		PrizeIndex:       a.PrizeIndex,
		Unit:             a.Unit,
		Name:             a.Name,
		Grade:            a.Grade,
		SpecialKind:      gacha.SpecialKind(a.SpecialKind),
		PrizeKind:        gacha.PrizeKind(a.PrizeKind),
		CashFen:          a.CashFen,
		PointsAmount:     a.PointsAmount,
		CouponTemplateNo: a.CouponTemplateNo,
		SkuId:            a.SkuID,
	}
}

func toWarehouseItem(item *store.WarehouseItem) *gacha.WarehouseItem {
	if item == nil {
		return nil
	}
	out := &gacha.WarehouseItem{
		Id:              item.ID,
		UserId:          item.UserID,
		ItemType:        gacha.WarehouseItemType(item.ItemType),
		SourceType:      item.SourceType,
		SourceRequestId: item.SourceRequestID,
		PoolId:          item.PoolID,
		PrizeIndex:      item.PrizeIndex,
		BoxTemplateId:   item.BoxTemplateID,
		SkuId:           item.SkuID,
		Name:            item.Name,
		ImageUrl:        item.ImageURL,
		Quantity:        item.Quantity,
		Status:          gacha.WarehouseStatus(item.Status),
		ExpiresAt:       unixPtr(item.ExpiresAt),
		CreatedAt:       item.CreatedAt.Unix(),
		OpenedAt:        unixPtr(item.OpenedAt),
	}
	for _, d := range item.DropItems {
		out.DropItems = append(out.DropItems, &gacha.BoxDropItem{
			ItemNo: d.ItemNo, SkuId: d.SkuID, Name: d.Name, ImageUrl: d.ImageURL,
			Weight: d.Weight, Probability: d.Probability, Quantity: d.Quantity, Remaining: d.Remaining,
		})
	}
	return out
}

func toBoxOpenRecord(r *store.BoxOpenRecord) *gacha.BoxOpenRecord {
	return &gacha.BoxOpenRecord{
		Id: r.ID, BoxItemId: r.BoxItemID, RequestId: r.RequestID, ResultItemId: r.ResultItemID,
		ItemNo: r.ItemNo, SkuId: r.SkuID, Name: r.Name, CreatedAt: r.CreatedAt.Unix(),
	}
}

func toBoxTemplate(t *store.BoxTemplate) *gacha.BoxTemplate {
	if t == nil {
		return nil
	}
	out := &gacha.BoxTemplate{
		Id: t.ID, Name: t.Name, Description: t.Description, ImageUrl: t.ImageURL,
		ExpiresDays: t.ExpiresDays, DailyOpenLimit: t.DailyOpenLimit, Status: t.Status,
		CreatedAt: t.CreatedAt.Unix(), UpdatedAt: t.UpdatedAt.Unix(),
	}
	for _, d := range t.DropItems {
		out.DropItems = append(out.DropItems, &gacha.BoxDropItem{
			ItemNo: d.ItemNo, SkuId: d.SkuID, Name: d.Name, ImageUrl: d.ImageURL,
			Weight: d.Weight, Probability: d.Probability, Quantity: d.Quantity, Remaining: d.Remaining,
		})
	}
	return out
}

func fromBoxDropItems(items []*gacha.BoxDropItem) []store.BoxDropInput {
	out := make([]store.BoxDropInput, 0, len(items))
	for _, d := range items {
		if d == nil {
			continue
		}
		out = append(out, store.BoxDropInput{
			ItemNo: d.ItemNo, SkuID: d.SkuId, Name: d.Name, ImageURL: d.ImageUrl,
			Weight: d.Weight, Quantity: d.Quantity, Remaining: d.Remaining,
		})
	}
	return out
}

func toPrizeInputs(prizes []*gacha.Prize) []store.PrizeInput {
	out := make([]store.PrizeInput, 0, len(prizes))
	for _, p := range prizes {
		if p == nil {
			continue
		}
		stage := p.StageOrder
		if stage == 0 && p.SpecialKind == gacha.SpecialKind_SPECIAL_KIND_LUCKY {
			if parsed, err := strconv.ParseInt(strings.TrimSpace(p.TargetValue), 10, 32); err == nil && parsed > 0 {
				stage = int32(parsed)
			}
		}
		out = append(out, store.PrizeInput{
			PrizeIndex:       p.PrizeIndex,
			Name:             p.Name,
			Grade:            p.Grade,
			Weight:           p.Weight,
			Quantity:         p.Quantity,
			PrizeKind:        int32(p.PrizeKind),
			CashFen:          p.CashFen,
			PointsAmount:     p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo,
			SkuID:            p.SkuId,
			ImageURL:         p.ImageUrl,
			SpecialKind:      int32(p.SpecialKind),
			StageOrder:       stage,
			TargetValue:      p.TargetValue,
		})
	}
	return out
}

func mapError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	logx.WithContext(ctx).Errorf("gacha store: %v", err)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, "not found")
	case errors.Is(err, store.ErrSoldOut):
		return status.Error(codes.ResourceExhausted, "sold out")
	case errors.Is(err, store.ErrPrizeExhausted):
		return status.Error(codes.ResourceExhausted, "prize pool exhausted")
	case errors.Is(err, store.ErrConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, store.ErrForbidden):
		return status.Error(codes.PermissionDenied, "forbidden")
	case errors.Is(err, store.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, "tenant_id missing")
	case errors.Is(err, store.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, "internal error")
	}
}

func parseOffset(token string) int {
	if token == "" {
		return 0
	}
	n, err := strconv.Atoi(token)
	if err != nil || n < 0 {
		return 0
	}
	return n
}

func nextToken(offset, limit, count int) string {
	if count < limit {
		return ""
	}
	return strconv.Itoa(offset + limit)
}

func pageSize(n int32) int {
	if n <= 0 {
		return 20
	}
	if n > 100 {
		return 100
	}
	return int(n)
}
