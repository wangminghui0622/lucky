package logic

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type storedFortuneItem struct {
	Type              json.RawMessage `json:"type"`
	Value             string          `json:"value"`
	Quantity          uint32          `json:"quantity"`
	CustomAmountMinor int64           `json:"customAmountMinor"`
	Name              string          `json:"name"`
	Thumbnail         string          `json:"thumbnail"`
	Extra             string          `json:"extra"`
}

func fortuneItemTypeToWire(t marketing.FortuneRewardItemType) string {
	if name, ok := marketing.FortuneRewardItemType_name[int32(t)]; ok {
		return name
	}
	return marketing.FortuneRewardItemType_FORTUNE_REWARD_ITEM_TYPE_UNSPECIFIED.String()
}

func fortuneItemTypeFromWire(raw string) marketing.FortuneRewardItemType {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return marketing.FortuneRewardItemType_FORTUNE_REWARD_ITEM_TYPE_UNSPECIFIED
	}
	if value, ok := marketing.FortuneRewardItemType_value[raw]; ok {
		return marketing.FortuneRewardItemType(value)
	}
	if value, ok := marketing.FortuneRewardItemType_value["FORTUNE_REWARD_ITEM_TYPE_"+strings.ToUpper(raw)]; ok {
		return marketing.FortuneRewardItemType(value)
	}
	if parsed, err := strconv.Atoi(raw); err == nil {
		return marketing.FortuneRewardItemType(parsed)
	}
	return marketing.FortuneRewardItemType_FORTUNE_REWARD_ITEM_TYPE_UNSPECIFIED
}

func fortuneRewardToProto(row *store.FortuneRewardRow) *marketing.FortuneReward {
	if row == nil {
		return nil
	}
	out := &marketing.FortuneReward{
		Id: row.ID, Name: row.Name, ExchangePoints: row.ExchangePoints, DirectBuyMinor: row.DirectBuyMinor,
		Stock: row.Stock, StartAtUnixMillis: millis(row.StartAt), EndAtUnixMillis: millis(row.EndAt),
		CashbackMinor: row.CashbackMinor, CoverUrl: row.CoverURL, Tag: row.Tag, Enabled: row.Enabled != 0,
		CreatedAtUnixMillis: uint64(row.CreatedAt.UnixMilli()), UpdatedAtUnixMillis: uint64(row.UpdatedAt.UnixMilli()),
	}
	var items []storedFortuneItem
	if strings.TrimSpace(row.RewardsJSON) != "" {
		_ = json.Unmarshal([]byte(row.RewardsJSON), &items)
	}
	for _, item := range items {
		wire := strings.TrimSpace(strings.Trim(string(item.Type), `"`))
		out.Rewards = append(out.Rewards, &marketing.FortuneRewardItem{
			Type: fortuneItemTypeFromWire(wire), Value: item.Value, Quantity: item.Quantity,
			CustomAmountMinor: item.CustomAmountMinor, Name: item.Name, Thumbnail: item.Thumbnail, Extra: item.Extra,
		})
	}
	return out
}

func fortuneRewardFromProto(in *marketing.FortuneReward, tenant int64) (*store.FortuneRewardRow, error) {
	if in == nil {
		return nil, errors.New("fortune reward is required")
	}
	name := strings.TrimSpace(in.Name)
	if name == "" {
		return nil, errors.New("fortune reward name is required")
	}
	items := make([]storedFortuneItem, 0, len(in.Rewards))
	for _, item := range in.Rewards {
		if item == nil {
			continue
		}
		wire, _ := json.Marshal(fortuneItemTypeToWire(item.Type))
		items = append(items, storedFortuneItem{
			Type: wire, Value: item.Value, Quantity: item.Quantity,
			CustomAmountMinor: item.CustomAmountMinor, Name: item.Name, Thumbnail: item.Thumbnail, Extra: item.Extra,
		})
	}
	raw, err := json.Marshal(items)
	if err != nil {
		return nil, err
	}
	enabled := int64(0)
	if in.Enabled {
		enabled = 1
	}
	return &store.FortuneRewardRow{
		ID: in.Id, TenantID: tenant, Name: name, ExchangePoints: in.ExchangePoints,
		DirectBuyMinor: in.DirectBuyMinor, Stock: in.Stock,
		StartAt: timeFromMillis(in.StartAtUnixMillis), EndAt: timeFromMillis(in.EndAtUnixMillis),
		CashbackMinor: in.CashbackMinor, RewardsJSON: string(raw), CoverURL: in.CoverUrl,
		Tag: in.Tag, Enabled: enabled,
	}, nil
}

type ListFortuneRewardsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListFortuneRewardsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListFortuneRewardsLogic {
	return &ListFortuneRewardsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListFortuneRewardsLogic) ListFortuneRewards(in *marketing.ListFortuneRewardsRequest) (*marketing.ListFortuneRewardsReply, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	page, size := pageParams(in.Page, in.PageSize)
	rewards := store.NewFortuneRewardStore(l.svcCtx.DB)
	rows, total, err := rewards.List(l.ctx, uint64(tenant), page, size)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &marketing.ListFortuneRewardsReply{Total: uint64(total), Items: make([]*marketing.FortuneReward, 0, len(rows))}
	for i := range rows {
		reply.Items = append(reply.Items, fortuneRewardToProto(&rows[i]))
	}
	return reply, nil
}

type GetFortuneRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetFortuneRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetFortuneRewardLogic {
	return &GetFortuneRewardLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetFortuneRewardLogic) GetFortuneReward(in *marketing.GetFortuneRewardRequest) (*marketing.FortuneReward, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	rewards := store.NewFortuneRewardStore(l.svcCtx.DB)
	row, err := rewards.Get(l.ctx, uint64(tenant), in.Id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "fortune reward not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return fortuneRewardToProto(row), nil
}

type UpsertFortuneRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertFortuneRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertFortuneRewardLogic {
	return &UpsertFortuneRewardLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpsertFortuneRewardLogic) UpsertFortuneReward(in *marketing.UpsertFortuneRewardRequest) (*marketing.FortuneReward, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	row, err := fortuneRewardFromProto(in.Reward, tenant)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	rewards := store.NewFortuneRewardStore(l.svcCtx.DB)
	saved, err := rewards.Upsert(l.ctx, row)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "fortune reward not found")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return fortuneRewardToProto(saved), nil
}
