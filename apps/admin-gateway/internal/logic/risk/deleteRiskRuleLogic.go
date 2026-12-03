package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type DeleteRiskRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewDeleteRiskRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRiskRuleLogic {
	return &DeleteRiskRuleLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *DeleteRiskRuleLogic) DeleteRiskRule(req *types.DeleteRiskRuleReq) (*types.DeleteRiskRuleResp, error) {
	reply, err := l.svcCtx.BaseRpc.DeleteRiskRule(l.ctx, &base.DeleteRiskRuleRequest{Id: req.Id})
	if err != nil {
		return nil, err
	}
	return &types.DeleteRiskRuleResp{Deleted: reply.Deleted}, nil
}
