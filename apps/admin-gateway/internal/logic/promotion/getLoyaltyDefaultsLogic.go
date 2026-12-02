package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetLoyaltyDefaultsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLoyaltyDefaultsLogic {
	return &GetLoyaltyDefaultsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetLoyaltyDefaultsLogic) GetLoyaltyDefaults(req *types.PutLoyaltyDefaultsReq) (*types.LoyaltyDefaultsResp, error) {
	reply, err := l.svcCtx.MarketingRpc.GetTenantLoyaltyDefaults(l.ctx, &marketing.GetTenantLoyaltyDefaultsRequest{TenantId: uint64(req.TenantId)})
	if err != nil {
		return nil, err
	}
	return &types.LoyaltyDefaultsResp{
		TenantId: reply.TenantId, LoyaltyPointsPerMajor: reply.LoyaltyPointsPerMajor, MaxGrossBps: reply.MaxGrossBps,
	}, nil
}
