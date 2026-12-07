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

type PublishRiskPolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishRiskPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishRiskPolicyLogic {
	return &PublishRiskPolicyLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PublishRiskPolicyLogic) PublishRiskPolicy(req *types.PublishRiskPolicyReq) (*types.RiskPolicyVersionItem, error) {
	policyStatus := parseRiskPolicyStatus(req.Status)
	if policyStatus != base.RiskPolicyStatus_RISK_POLICY_STATUS_SHADOW &&
		policyStatus != base.RiskPolicyStatus_RISK_POLICY_STATUS_CANARY {
		return nil, status.Error(codes.InvalidArgument, "status must be SHADOW or CANARY")
	}
	reply, err := l.svcCtx.BaseRpc.PublishRiskPolicy(l.ctx, &base.PublishRiskPolicyRequest{
		PolicyId: req.PolicyId, Version: req.Version, SceneCode: req.SceneCode,
		Status: policyStatus, Rules: toRiskPolicyRules(req.Rules),
	})
	if err != nil {
		return nil, err
	}
	out := toRiskPolicyItem(reply)
	return &out, nil
}
