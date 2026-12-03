package infinite

import (
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
)

func poolStatus(status infinitepb.PoolStatus) string {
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

func toPool(pool *infinitepb.Pool) types.InfinitePoolItem {
	if pool == nil {
		return types.InfinitePoolItem{}
	}
	out := types.InfinitePoolItem{
		PoolId: pool.Id, Name: pool.Name, Status: poolStatus(pool.Status),
		PriceFen: pool.PriceFen, ConfigJson: pool.ConfigJson,
		Version: pool.Version, PublishedAt: pool.PublishedAt,
		CreatedAt: pool.CreatedAt, UpdatedAt: pool.UpdatedAt,
	}
	for _, g := range pool.Groups {
		out.Groups = append(out.Groups, types.InfinitePrizeGroup{
			GroupCode: g.GroupCode, Name: g.Name, Weight: g.Weight, SortOrder: g.SortOrder,
		})
	}
	for _, p := range pool.Prizes {
		out.Prizes = append(out.Prizes, types.InfinitePrize{
			PrizeIndex: p.PrizeIndex, Name: p.Name, Grade: p.Grade, Weight: p.Weight,
			StockMode: int32(p.StockMode), Quantity: p.Quantity, Remaining: p.Remaining,
			IsPrize: p.IsPrize, PrizeKind: int32(p.PrizeKind), CashFen: p.CashFen,
			PointsAmount: p.PointsAmount, CouponTemplateNo: p.CouponTemplateNo,
			ImageUrl: p.ImageUrl, SkuId: p.SkuId, BoxTemplateId: p.BoxTemplateId, GroupCode: p.GroupCode,
		})
	}
	return out
}

func toGroups(groups []types.InfinitePrizeGroup) []*infinitepb.PrizeGroup {
	out := make([]*infinitepb.PrizeGroup, 0, len(groups))
	for _, g := range groups {
		out = append(out, &infinitepb.PrizeGroup{
			GroupCode: g.GroupCode, Name: g.Name, Weight: g.Weight, SortOrder: g.SortOrder,
		})
	}
	return out
}

func toPrizes(prizes []types.InfinitePrize) []*infinitepb.Prize {
	out := make([]*infinitepb.Prize, 0, len(prizes))
	for _, p := range prizes {
		out = append(out, &infinitepb.Prize{
			PrizeIndex: p.PrizeIndex, Name: p.Name, Grade: p.Grade, Weight: p.Weight,
			StockMode: infinitepb.StockMode(p.StockMode), Quantity: p.Quantity,
			Remaining: p.Remaining, IsPrize: p.IsPrize, PrizeKind: infinitepb.PrizeKind(p.PrizeKind),
			CashFen: p.CashFen, PointsAmount: p.PointsAmount, CouponTemplateNo: p.CouponTemplateNo,
			ImageUrl: p.ImageUrl, SkuId: p.SkuId, BoxTemplateId: p.BoxTemplateId, GroupCode: p.GroupCode,
		})
	}
	return out
}

func toBoxTemplate(t *gachapb.BoxTemplate) types.InfiniteBoxTemplate {
	if t == nil {
		return types.InfiniteBoxTemplate{}
	}
	out := types.InfiniteBoxTemplate{
		Id: t.Id, Name: t.Name, Description: t.Description, ImageUrl: t.ImageUrl,
		ExpiresDays: t.ExpiresDays, DailyOpenLimit: t.DailyOpenLimit, Status: t.Status,
		CreatedAt: t.CreatedAt, UpdatedAt: t.UpdatedAt,
	}
	for _, d := range t.DropItems {
		out.DropItems = append(out.DropItems, types.InfiniteBoxDropItem{
			ItemNo: d.ItemNo, SkuId: d.SkuId, Name: d.Name, ImageUrl: d.ImageUrl,
			Weight: d.Weight, Quantity: d.Quantity, Remaining: d.Remaining,
		})
	}
	return out
}

func toBoxDropItems(items []types.InfiniteBoxDropItem) []*gachapb.BoxDropItem {
	out := make([]*gachapb.BoxDropItem, 0, len(items))
	for _, d := range items {
		out = append(out, &gachapb.BoxDropItem{
			ItemNo: d.ItemNo, SkuId: d.SkuId, Name: d.Name, ImageUrl: d.ImageUrl,
			Weight: d.Weight, Quantity: d.Quantity, Remaining: d.Remaining,
		})
	}
	return out
}
