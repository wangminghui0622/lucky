package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetRiskPolicyConfigsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetRiskPolicyConfigsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRiskPolicyConfigsLogic {
	return &GetRiskPolicyConfigsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetRiskPolicyConfigsLogic) GetRiskPolicyConfigs(req *types.GetRiskPolicyConfigsReq) (*types.RiskPolicyConfigsResp, error) {
	reply, err := l.svcCtx.BaseRpc.GetRiskPolicyConfigs(l.ctx, &base.GetRiskPolicyConfigsRequest{SceneCode: req.SceneCode})
	if err != nil {
		return nil, err
	}
	return &types.RiskPolicyConfigsResp{
		Canary: toRiskCanaryConfigItem(reply.Canary),
		Shadow: toRiskShadowConfigItem(reply.Shadow),
	}, nil
}
