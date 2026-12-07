package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetRiskShadowConfigLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSetRiskShadowConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRiskShadowConfigLogic {
	return &SetRiskShadowConfigLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *SetRiskShadowConfigLogic) SetRiskShadowConfig(req *types.SetRiskShadowConfigReq) (*types.RiskShadowConfigItem, error) {
	reply, err := l.svcCtx.BaseRpc.SetRiskShadowConfig(l.ctx, &base.SetRiskShadowConfigRequest{
		SceneCode: req.SceneCode, PolicyId: req.PolicyId, PolicyVersion: req.PolicyVersion,
		Enabled: req.Enabled,
	})
	if err != nil {
		return nil, err
	}
	out := toRiskShadowConfigItem(reply)
	return &out, nil
}
