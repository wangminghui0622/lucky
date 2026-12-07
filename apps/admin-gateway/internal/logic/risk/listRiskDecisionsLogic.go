package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRiskDecisionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListRiskDecisionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskDecisionsLogic {
	return &ListRiskDecisionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListRiskDecisionsLogic) ListRiskDecisions(req *types.ListRiskDecisionsReq) (*types.ListRiskDecisionsResp, error) {
	reply, err := l.svcCtx.BaseRpc.ListRiskDecisions(l.ctx, &base.ListRiskDecisionsRequest{
		PageSize: req.PageSize, BeforeId: req.BeforeId, SceneCode: req.SceneCode, UserId: req.UserId,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListRiskDecisionsResp{
		Items: make([]types.RiskDecisionItem, 0, len(reply.Items)), NextBeforeId: reply.NextBeforeId,
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, toRiskDecisionItem(item))
	}
	return out, nil
}
