package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTenantLoyaltyDefaultsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetTenantLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTenantLoyaltyDefaultsLogic {
	return &GetTenantLoyaltyDefaultsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetTenantLoyaltyDefaultsLogic) GetTenantLoyaltyDefaults(in *marketing.GetTenantLoyaltyDefaultsRequest) (*marketing.TenantLoyaltyDefaults, error) {
	// todo: add your logic here and delete this line

	return &marketing.TenantLoyaltyDefaults{}, nil
}
