package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	action := parseRiskAction(req.Action)
	if req.Action != "" && action == base.RiskDecisionAction_RISK_DECISION_ACTION_UNSPECIFIED {
		return nil, status.Error(codes.InvalidArgument, "invalid risk action")
	}
	rule, err := l.svcCtx.BaseRpc.SaveRiskRule(l.ctx, &base.SaveRiskRuleRequest{
		Id:            req.Id,
		RuleNo:        req.RuleNo,
		Scene:         req.Scene,
		FactKey:       req.FactKey,
		Op:            req.Op,
		ExpectedValue: req.ExpectedValue,
		Severity:      req.Severity,
		Action:        action,
		Enabled:       req.Enabled,
	})
	if err != nil {
		return nil, err
	}
	out := toRiskRule(rule)
	return &out, nil
}
