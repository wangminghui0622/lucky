package match

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	matchpb "lucky/apps/gacha/match"

	"github.com/zeromicro/go-zero/core/logx"
)

type MemoryMatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMemoryMatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MemoryMatchLogic {
	return &MemoryMatchLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *MemoryMatchLogic) GetRules() (*types.GetMemoryMatchGlobalRulesResp, error) {
	reply, err := l.svcCtx.MatchRpc.GetMemoryMatchGlobalRules(l.ctx, &matchpb.GetMemoryMatchGlobalRulesRequest{})
	if err != nil {
		return nil, err
	}
	return &types.GetMemoryMatchGlobalRulesResp{Rules: rulesFromProto(reply.Rules)}, nil
}

func (l *MemoryMatchLogic) SaveRules(req *types.SaveMemoryMatchGlobalRulesReq) (*types.SaveMemoryMatchGlobalRulesResp, error) {
	reply, err := l.svcCtx.MatchRpc.SaveMemoryMatchGlobalRules(l.ctx, &matchpb.SaveMemoryMatchGlobalRulesRequest{
		Rules: rulesToProto(&req.Rules),
	})
	if err != nil {
		return nil, err
	}
	return &types.SaveMemoryMatchGlobalRulesResp{Rules: rulesFromProto(reply.Rules)}, nil
}

func (l *MemoryMatchLogic) ListDeckTemplates(req *types.ListMemoryMatchDeckTemplatesReq) (*types.ListMemoryMatchDeckTemplatesResp, error) {
	reply, err := l.svcCtx.MatchRpc.ListMemoryMatchDeckTemplates(l.ctx, &matchpb.ListMemoryMatchDeckTemplatesRequest{
		Keyword: req.Keyword, Status: req.Status, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListMemoryMatchDeckTemplatesResp{Items: make([]types.MemoryMatchDeckTemplate, 0, len(reply.Items)), Total: reply.Total}
	for _, item := range reply.Items {
		out.Items = append(out.Items, deckFromProto(item))
	}
	return out, nil
}

func (l *MemoryMatchLogic) SaveDeckTemplate(req *types.SaveMemoryMatchDeckTemplateReq) (*types.SaveMemoryMatchDeckTemplateResp, error) {
	template := req.Template
	reply, err := l.svcCtx.MatchRpc.SaveMemoryMatchDeckTemplate(l.ctx, &matchpb.SaveMemoryMatchDeckTemplateRequest{
		Template: &matchpb.MemoryMatchDeckTemplate{
			Id: template.Id, Name: template.Name, Status: template.Status,
			TotalCards: template.TotalCards, Weight: template.Weight, ConfigJson: template.ConfigJson,
		},
	})
	if err != nil {
		return nil, err
	}
	return &types.SaveMemoryMatchDeckTemplateResp{Template: deckFromProto(reply.Template)}, nil
}

func (l *MemoryMatchLogic) DeleteDeckTemplate(id int64) (*types.DeleteMemoryMatchDeckTemplateResp, error) {
	reply, err := l.svcCtx.MatchRpc.DeleteMemoryMatchDeckTemplate(l.ctx, &matchpb.DeleteMemoryMatchDeckTemplateRequest{Id: id})
	if err != nil {
		return nil, err
	}
	return &types.DeleteMemoryMatchDeckTemplateResp{Deleted: reply.Deleted}, nil
}

func (l *MemoryMatchLogic) ListAppearances(req *types.ListMemoryMatchAppearancesReq) (*types.ListMemoryMatchAppearancesResp, error) {
	reply, err := l.svcCtx.MatchRpc.ListMemoryMatchAppearances(l.ctx, &matchpb.ListMemoryMatchAppearancesRequest{
		Type: req.Type, Status: req.Status, Keyword: req.Keyword, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListMemoryMatchAppearancesResp{Items: make([]types.MemoryMatchAppearanceItem, 0, len(reply.Items)), Total: reply.Total}
	for _, item := range reply.Items {
		out.Items = append(out.Items, appearanceFromProto(item))
	}
	return out, nil
}

func (l *MemoryMatchLogic) SaveAppearance(req *types.SaveMemoryMatchAppearanceReq) (*types.SaveMemoryMatchAppearanceResp, error) {
	item := req.Item
	reply, err := l.svcCtx.MatchRpc.SaveMemoryMatchAppearance(l.ctx, &matchpb.SaveMemoryMatchAppearanceRequest{
		Item: &matchpb.MemoryMatchAppearanceItem{
			Id: item.Id, Type: item.Type, Name: item.Name, ImageUrl: item.ImageUrl,
			BackImageUrl: item.BackImageUrl, Status: item.Status, Free: item.Free,
			ExchangePoints: item.ExchangePoints, FunctionType: item.FunctionType,
			FunctionConfig: item.FunctionConfig, Weight: item.Weight,
		},
	})
	if err != nil {
		return nil, err
	}
	return &types.SaveMemoryMatchAppearanceResp{Item: appearanceFromProto(reply.Item)}, nil
}

func (l *MemoryMatchLogic) DeleteAppearance(id int64) (*types.DeleteMemoryMatchAppearanceResp, error) {
	reply, err := l.svcCtx.MatchRpc.DeleteMemoryMatchAppearance(l.ctx, &matchpb.DeleteMemoryMatchAppearanceRequest{Id: id})
	if err != nil {
		return nil, err
	}
	return &types.DeleteMemoryMatchAppearanceResp{Deleted: reply.Deleted}, nil
}

func rulesFromProto(rules *matchpb.MemoryMatchGlobalRules) types.MemoryMatchGlobalRules {
	if rules == nil {
		return types.MemoryMatchGlobalRules{}
	}
	return types.MemoryMatchGlobalRules{
		Id: rules.Id, Name: rules.Name, PairProbabilityMode: rules.PairProbabilityMode,
		InitialHandCount: rules.InitialHandCount, PairSize: rules.PairSize, ReplenishCount: rules.ReplenishCount,
		SecondDestinyEnabled: rules.SecondDestinyEnabled, DestinyDoubleEnabled: rules.DestinyDoubleEnabled,
		DestinyIncome: rules.DestinyIncome, DoubleDestinyBuff: rules.DoubleDestinyBuff,
		DestinyReplenishCost: rules.DestinyReplenishCost, ResumeEnabled: rules.ResumeEnabled,
		HostModeEnabled: rules.HostModeEnabled, HostMinPairs: rules.HostMinPairs, HostShareBps: rules.HostShareBps,
		RevenueBase: rules.RevenueBase, LedgerType: rules.LedgerType, Status: rules.Status,
		CreatedAt: rules.CreatedAt, UpdatedAt: rules.UpdatedAt,
	}
}

func rulesToProto(rules *types.MemoryMatchGlobalRules) *matchpb.MemoryMatchGlobalRules {
	if rules == nil {
		return nil
	}
	return &matchpb.MemoryMatchGlobalRules{
		Id: rules.Id, Name: rules.Name, PairProbabilityMode: rules.PairProbabilityMode,
		InitialHandCount: rules.InitialHandCount, PairSize: rules.PairSize, ReplenishCount: rules.ReplenishCount,
		SecondDestinyEnabled: rules.SecondDestinyEnabled, DestinyDoubleEnabled: rules.DestinyDoubleEnabled,
		DestinyIncome: rules.DestinyIncome, DoubleDestinyBuff: rules.DoubleDestinyBuff,
		DestinyReplenishCost: rules.DestinyReplenishCost, ResumeEnabled: rules.ResumeEnabled,
		HostModeEnabled: rules.HostModeEnabled, HostMinPairs: rules.HostMinPairs, HostShareBps: rules.HostShareBps,
		RevenueBase: rules.RevenueBase, LedgerType: rules.LedgerType, Status: rules.Status,
	}
}

func deckFromProto(item *matchpb.MemoryMatchDeckTemplate) types.MemoryMatchDeckTemplate {
	if item == nil {
		return types.MemoryMatchDeckTemplate{}
	}
	return types.MemoryMatchDeckTemplate{
		Id: item.Id, Name: item.Name, Status: item.Status, TotalCards: item.TotalCards,
		Weight: item.Weight, ConfigJson: item.ConfigJson, CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}

func appearanceFromProto(item *matchpb.MemoryMatchAppearanceItem) types.MemoryMatchAppearanceItem {
	if item == nil {
		return types.MemoryMatchAppearanceItem{}
	}
	return types.MemoryMatchAppearanceItem{
		Id: item.Id, Type: item.Type, Name: item.Name, ImageUrl: item.ImageUrl,
		BackImageUrl: item.BackImageUrl, Status: item.Status, Free: item.Free,
		ExchangePoints: item.ExchangePoints, FunctionType: item.FunctionType,
		FunctionConfig: item.FunctionConfig, Weight: item.Weight,
		CreatedAt: item.CreatedAt, UpdatedAt: item.UpdatedAt,
	}
}
