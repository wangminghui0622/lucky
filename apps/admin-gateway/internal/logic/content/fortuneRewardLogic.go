package content

import (
	"strings"

	"lucky/apps/admin-gateway/internal/types"
	marketingpb "lucky/apps/marketing/marketing"
)

func fortuneItemFromType(item types.FortuneRewardItem) *marketingpb.FortuneRewardItem {
	out := &marketingpb.FortuneRewardItem{
		Value: item.Value, Quantity: item.Quantity, CustomAmountMinor: item.CustomAmountMinor,
		Name: item.Name, Thumbnail: item.Thumbnail, Extra: item.Extra,
	}
	wire := strings.TrimSpace(item.Type)
	if value, ok := marketingpb.FortuneRewardItemType_value[wire]; ok {
		out.Type = marketingpb.FortuneRewardItemType(value)
	} else if value, ok := marketingpb.FortuneRewardItemType_value["FORTUNE_REWARD_ITEM_TYPE_"+strings.ToUpper(wire)]; ok {
		out.Type = marketingpb.FortuneRewardItemType(value)
	}
	return out
}

func fortuneRewardToType(item *marketingpb.FortuneReward) types.FortuneReward {
	if item == nil {
		return types.FortuneReward{}
	}
	out := types.FortuneReward{
		Id: item.Id, Name: item.Name, ExchangePoints: item.ExchangePoints, DirectBuyMinor: item.DirectBuyMinor,
		Stock: item.Stock, StartAtUnixMillis: item.StartAtUnixMillis, EndAtUnixMillis: item.EndAtUnixMillis,
		CashbackMinor: item.CashbackMinor, CoverUrl: item.CoverUrl, Tag: item.Tag, Enabled: item.Enabled,
		CreatedAtUnixMillis: item.CreatedAtUnixMillis, UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
		Rewards: make([]types.FortuneRewardItem, 0, len(item.Rewards)),
	}
	for _, reward := range item.Rewards {
		if reward == nil {
			continue
		}
		out.Rewards = append(out.Rewards, types.FortuneRewardItem{
			Type: reward.Type.String(), Value: reward.Value, Quantity: reward.Quantity,
			CustomAmountMinor: reward.CustomAmountMinor, Name: reward.Name, Thumbnail: reward.Thumbnail,
			Extra: reward.Extra,
		})
	}
	return out
}

func (l *Logic) ListFortuneRewards(req *types.ContentListReq) (*types.FortuneRewardListResp, error) {
	page, size := pageParams(req.Page, req.PageSize)
	reply, err := l.svcCtx.MarketingRpc.ListFortuneRewards(l.ctx, &marketingpb.ListFortuneRewardsRequest{Page: page, PageSize: size})
	if err != nil {
		return nil, err
	}
	out := &types.FortuneRewardListResp{Total: reply.Total, Items: make([]types.FortuneReward, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, fortuneRewardToType(item))
	}
	return out, nil
}

func (l *Logic) GetFortuneReward(id uint64) (*types.FortuneReward, error) {
	item, err := l.svcCtx.MarketingRpc.GetFortuneReward(l.ctx, &marketingpb.GetFortuneRewardRequest{Id: id})
	if err != nil {
		return nil, err
	}
	out := fortuneRewardToType(item)
	return &out, nil
}

func (l *Logic) UpsertFortuneReward(req *types.FortuneRewardUpsertReq) (*types.FortuneReward, error) {
	pb := &marketingpb.FortuneReward{
		Id: req.Id, Name: req.Name, ExchangePoints: req.ExchangePoints, DirectBuyMinor: req.DirectBuyMinor,
		Stock: req.Stock, StartAtUnixMillis: req.StartAtUnixMillis, EndAtUnixMillis: req.EndAtUnixMillis,
		CashbackMinor: req.CashbackMinor, CoverUrl: req.CoverUrl, Tag: req.Tag, Enabled: req.Enabled,
		Rewards: make([]*marketingpb.FortuneRewardItem, 0, len(req.Rewards)),
	}
	for _, reward := range req.Rewards {
		pb.Rewards = append(pb.Rewards, fortuneItemFromType(reward))
	}
	item, err := l.svcCtx.MarketingRpc.UpsertFortuneReward(l.ctx, &marketingpb.UpsertFortuneRewardRequest{
		RequestId: req.RequestId, Reward: pb,
	})
	if err != nil {
		return nil, err
	}
	out := fortuneRewardToType(item)
	return &out, nil
}
