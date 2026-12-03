package gacha

import (
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"
)

func pageToken(page, size int) string {
	if page <= 1 {
		return ""
	}
	return strconv.Itoa((page - 1) * size)
}

func poolStatusName(status gacha.PoolStatus) string {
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

func poolStatusValue(status string) gacha.PoolStatus {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "DRAFT":
		return gacha.PoolStatus_POOL_STATUS_DRAFT
	case "LIVE":
		return gacha.PoolStatus_POOL_STATUS_LIVE
	case "SOLD_OUT":
		return gacha.PoolStatus_POOL_STATUS_SOLD_OUT
	case "SETTLED":
		return gacha.PoolStatus_POOL_STATUS_SETTLED
	case "VOID":
		return gacha.PoolStatus_POOL_STATUS_VOID
	default:
		return gacha.PoolStatus_POOL_STATUS_UNSPECIFIED
	}
}

func prizeKindValue(kind string) gacha.PrizeKind {
	switch strings.ToUpper(strings.TrimSpace(kind)) {
	case "CASH":
		return gacha.PrizeKind_PRIZE_KIND_CASH
	case "POINTS":
		return gacha.PrizeKind_PRIZE_KIND_POINTS
	case "COUPON":
		return gacha.PrizeKind_PRIZE_KIND_COUPON
	case "GOODS":
		return gacha.PrizeKind_PRIZE_KIND_GOODS
	default:
		return gacha.PrizeKind_PRIZE_KIND_NONE
	}
}

func prizeKindName(kind gacha.PrizeKind) string {
	switch kind {
	case gacha.PrizeKind_PRIZE_KIND_CASH:
		return "CASH"
	case gacha.PrizeKind_PRIZE_KIND_POINTS:
		return "POINTS"
	case gacha.PrizeKind_PRIZE_KIND_COUPON:
		return "COUPON"
	case gacha.PrizeKind_PRIZE_KIND_GOODS:
		return "GOODS"
	default:
		return "NONE"
	}
}

func specialKindValue(kind string) gacha.SpecialKind {
	switch strings.ToUpper(strings.TrimSpace(kind)) {
	case "LAST":
		return gacha.SpecialKind_SPECIAL_KIND_LAST
	case "LUCKY":
		return gacha.SpecialKind_SPECIAL_KIND_LUCKY
	case "MVP":
		return gacha.SpecialKind_SPECIAL_KIND_MVP
	default:
		return gacha.SpecialKind_SPECIAL_KIND_NONE
	}
}

func specialKindName(kind gacha.SpecialKind) string {
	switch kind {
	case gacha.SpecialKind_SPECIAL_KIND_LAST:
		return "LAST"
	case gacha.SpecialKind_SPECIAL_KIND_LUCKY:
		return "LUCKY"
	case gacha.SpecialKind_SPECIAL_KIND_MVP:
		return "MVP"
	default:
		return "NONE"
	}
}

func toPoolDetail(pool *gacha.Pool) *types.PoolDetail {
	if pool == nil {
		return nil
	}
	out := &types.PoolDetail{
		PoolId: pool.Id, Name: pool.Name, Status: poolStatusName(pool.Status),
		TotalTickets: pool.TotalTickets, PriceFen: pool.PriceFen, BucketCount: pool.BucketCount,
		RemainingTickets: pool.RemainingTickets, Version: pool.Version, PublishedAt: pool.PublishedAt,
		CreatedAt: pool.CreatedAt, UpdatedAt: pool.UpdatedAt,
	}
	for _, prize := range pool.Prizes {
		out.Prizes = append(out.Prizes, types.PoolPrize{
			PrizeIndex: prize.PrizeIndex, Name: prize.Name, Grade: prize.Grade, Weight: prize.Weight,
			Quantity: prize.Quantity, Remaining: prize.Remaining, IsPrize: prize.IsPrize,
			PrizeKind: prizeKindName(prize.PrizeKind), CashFen: prize.CashFen, PointsAmount: prize.PointsAmount,
			CouponTemplateNo: prize.CouponTemplateNo, SkuId: prize.SkuId, ImageUrl: prize.ImageUrl,
			SpecialKind: specialKindName(prize.SpecialKind), StageOrder: prize.StageOrder, TargetValue: prize.TargetValue,
		})
	}
	return out
}

func toPoolPrizes(prizes []types.PoolPrizeDraft) []*gacha.Prize {
	out := make([]*gacha.Prize, 0, len(prizes))
	for _, prize := range prizes {
		out = append(out, &gacha.Prize{
			PrizeIndex: prize.PrizeIndex, Name: prize.Name, Grade: prize.Grade, Weight: prize.Weight,
			Quantity: prize.Quantity, Remaining: prize.Quantity, IsPrize: prize.IsPrize,
			PrizeKind: prizeKindValue(prize.PrizeKind), CashFen: prize.CashFen, PointsAmount: prize.PointsAmount,
			CouponTemplateNo: prize.CouponTemplateNo, SkuId: prize.SkuId, ImageUrl: prize.ImageUrl,
			SpecialKind: specialKindValue(prize.SpecialKind), StageOrder: prize.StageOrder, TargetValue: prize.TargetValue,
		})
	}
	return out
}
