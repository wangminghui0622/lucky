package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutLoyaltyDefaultsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPutLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutLoyaltyDefaultsLogic {
	return &PutLoyaltyDefaultsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PutLoyaltyDefaultsLogic) PutLoyaltyDefaults(req *types.PutLoyaltyDefaultsReq) (*types.LoyaltyDefaultsResp, error) {
	reply, err := l.svcCtx.MarketingRpc.PutTenantLoyaltyDefaults(l.ctx, &marketing.PutTenantLoyaltyDefaultsRequest{
		Defaults: &marketing.TenantLoyaltyDefaults{
			TenantId: uint64(req.TenantId), LoyaltyPointsPerMajor: req.LoyaltyPointsPerMajor, MaxGrossBps: req.MaxGrossBps,
		},
	})
	if err != nil {
		return nil, err
	}
	return &types.LoyaltyDefaultsResp{
		TenantId: reply.TenantId, LoyaltyPointsPerMajor: reply.LoyaltyPointsPerMajor, MaxGrossBps: reply.MaxGrossBps,
	}, nil
}
