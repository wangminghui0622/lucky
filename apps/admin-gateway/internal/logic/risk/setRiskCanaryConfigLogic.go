package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetRiskCanaryConfigLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetRiskCanaryConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRiskCanaryConfigLogic {
	return &SetRiskCanaryConfigLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *SetRiskCanaryConfigLogic) SetRiskCanaryConfig(req *types.SetRiskCanaryConfigReq) (*types.RiskCanaryConfigItem, error) {
	reply, err := l.svcCtx.BaseRpc.SetRiskCanaryConfig(l.ctx, &base.SetRiskCanaryConfigRequest{
		SceneCode: req.SceneCode, PolicyId: req.PolicyId, PolicyVersion: req.PolicyVersion,
		PercentageBasisPoints: req.PercentageBasisPoints, Salt: req.Salt, Enabled: req.Enabled,
	})
	if err != nil {
		return nil, err
	}
	out := toRiskCanaryConfigItem(reply)
	return &out, nil
}
