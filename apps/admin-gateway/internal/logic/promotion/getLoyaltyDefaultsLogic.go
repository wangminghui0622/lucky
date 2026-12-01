// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetLoyaltyDefaultsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查看忠诚度默认值（promotion.tenant_loyalty:read）
func NewGetLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetLoyaltyDefaultsLogic {
	return &GetLoyaltyDefaultsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetLoyaltyDefaultsLogic) GetLoyaltyDefaults(req *types.PutLoyaltyDefaultsReq) (resp *types.PromotionResp, err error) {
	// todo: add your logic here and delete this line

	return
}
