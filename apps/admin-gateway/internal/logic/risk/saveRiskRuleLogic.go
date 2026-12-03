package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveRiskRuleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveRiskRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveRiskRuleLogic {
	return &SaveRiskRuleLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *SaveRiskRuleLogic) SaveRiskRule(req *types.SaveRiskRuleReq) (*types.RiskRule, error) {
	rule, err := l.svcCtx.BaseRpc.SaveRiskRule(l.ctx, &base.SaveRiskRuleRequest{
		Id:            req.Id,
		RuleNo:        req.RuleNo,
		Scene:         req.Scene,
		FactKey:       req.FactKey,
		Op:            req.Op,
		ExpectedValue: req.ExpectedValue,
		Severity:      req.Severity,
		Enabled:       req.Enabled,
	})
	if err != nil {
		return nil, err
	}
	out := toRiskRule(rule)
	return &out, nil
}
