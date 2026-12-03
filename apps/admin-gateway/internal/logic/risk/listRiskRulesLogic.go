package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRiskRulesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListRiskRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskRulesLogic {
	return &ListRiskRulesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListRiskRulesLogic) ListRiskRules(req *types.ListRiskRulesReq) (*types.ListRiskRulesResp, error) {
	reply, err := l.svcCtx.BaseRpc.ListRiskRules(l.ctx, &base.ListRiskRulesRequest{Scene: req.Scene})
	if err != nil {
		return nil, err
	}
	out := &types.ListRiskRulesResp{Rules: make([]types.RiskRule, 0, len(reply.Rules))}
	for _, row := range reply.Rules {
		out.Rules = append(out.Rules, toRiskRule(row))
	}
	return out, nil
}
