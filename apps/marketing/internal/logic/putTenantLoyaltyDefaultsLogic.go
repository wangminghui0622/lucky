package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutTenantLoyaltyDefaultsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPutTenantLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutTenantLoyaltyDefaultsLogic {
	return &PutTenantLoyaltyDefaultsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PutTenantLoyaltyDefaultsLogic) PutTenantLoyaltyDefaults(in *marketing.PutTenantLoyaltyDefaultsRequest) (*marketing.TenantLoyaltyDefaults, error) {
	// todo: add your logic here and delete this line

	return &marketing.TenantLoyaltyDefaults{}, nil
}
