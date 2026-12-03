package codex

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type CodexLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCodexLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CodexLogic {
	return &CodexLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CodexLogic) List(req *types.ListCollectionSetsReq) (*types.ListCollectionSetsResp, error) {
	reply, err := l.svcCtx.GachaRpc.ListCollectionSets(l.ctx, &gacha.ListCollectionSetsRequest{
		Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListCollectionSetsResp{
		Items: make([]types.CollectionSet, 0, len(reply.Items)),
		Total: reply.Total, Page: reply.Page, PageSize: reply.PageSize,
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, codexFromProto(item))
	}
	return out, nil
}

func (l *CodexLogic) Create(req *types.CreateCollectionSetReq) (*types.CollectionSet, error) {
	reply, err := l.svcCtx.GachaRpc.CreateCollectionSet(l.ctx, &gacha.CreateCollectionSetRequest{
		Code: req.Code, Name: req.Name, AccumulateType: req.AccumulateType,
		CycleType: req.CycleType, Sort: req.Sort, Status: req.Status,
		ConfigJson: req.ConfigJson, StartAt: req.StartAt, EndAt: req.EndAt,
	})
	if err != nil {
		return nil, err
	}
	item := codexFromProto(reply)
	return &item, nil
}

func (l *CodexLogic) Update(req *types.UpdateCollectionSetReq) (*types.CollectionSet, error) {
	reply, err := l.svcCtx.GachaRpc.UpdateCollectionSet(l.ctx, &gacha.UpdateCollectionSetRequest{
		Id: req.Id, Name: req.Name, AccumulateType: req.AccumulateType,
		CycleType: req.CycleType, Sort: req.Sort, Status: req.Status,
		ConfigJson: req.ConfigJson, StartAt: req.StartAt, EndAt: req.EndAt,
	})
	if err != nil {
		return nil, err
	}
	item := codexFromProto(reply)
	return &item, nil
}

func (l *CodexLogic) SetStatus(req *types.SetCollectionSetStatusReq) (*types.CollectionSet, error) {
	reply, err := l.svcCtx.GachaRpc.SetCollectionSetStatus(l.ctx, &gacha.SetCollectionSetStatusRequest{
		Id: req.Id, Status: req.Status,
	})
	if err != nil {
		return nil, err
	}
	item := codexFromProto(reply)
	return &item, nil
}

func (l *CodexLogic) Data(id int64) (*types.GetCollectionSetDataResp, error) {
	reply, err := l.svcCtx.GachaRpc.GetCollectionSetData(l.ctx, &gacha.GetCollectionSetDataRequest{Id: id})
	if err != nil {
		return nil, err
	}
	out := &types.GetCollectionSetDataResp{
		Participants: reply.Participants, Completed: reply.Completed,
		Claims: reply.Claims, PendingClaims: reply.PendingClaims,
		Rewards: make([]types.CollectionRewardStat, 0, len(reply.Rewards)),
	}
	for _, reward := range reply.Rewards {
		out.Rewards = append(out.Rewards, types.CollectionRewardStat{
			Name: reward.Name, Claimed: reward.Claimed, Stock: reward.Stock,
		})
	}
	return out, nil
}

func codexFromProto(item *gacha.CollectionSet) types.CollectionSet {
	if item == nil {
		return types.CollectionSet{}
	}
	return types.CollectionSet{
		Id: item.Id, Code: item.Code, Name: item.Name, Version: item.Version, Status: item.Status,
		AccumulateType: item.AccumulateType, CycleType: item.CycleType, Sort: item.Sort,
		ConfigJson: item.ConfigJson, StartAt: item.StartAt, EndAt: item.EndAt,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}
