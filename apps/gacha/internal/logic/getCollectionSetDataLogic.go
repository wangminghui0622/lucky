package logic

import (
	"context"
	"encoding/json"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCollectionSetDataLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCollectionSetDataLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCollectionSetDataLogic {
	return &GetCollectionSetDataLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetCollectionSetDataLogic) GetCollectionSetData(in *gacha.GetCollectionSetDataRequest) (*gacha.GetCollectionSetDataResponse, error) {
	tenant, err := collectionTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	row, err := findCollectionSet(l.ctx, l.svcCtx.DB, tenant, in.Id)
	if err != nil {
		return nil, err
	}
	out := &gacha.GetCollectionSetDataResponse{}
	var cfg collectionConfig
	if json.Unmarshal([]byte(row.ConfigJSON), &cfg) == nil {
		out.Participants = cfg.Participants
		out.Completed = cfg.Completed
		out.Claims = cfg.Claims
		out.PendingClaims = cfg.PendingClaims
		for _, reward := range cfg.Rewards {
			out.Rewards = append(out.Rewards, &gacha.CollectionRewardStat{
				Name: reward.Name, Claimed: reward.Claimed, Stock: reward.Stock,
			})
		}
	}
	if out.Rewards == nil {
		out.Rewards = []*gacha.CollectionRewardStat{}
	}
	return out, nil
}
