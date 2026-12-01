// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutLoyaltyDefaultsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 配置忠诚度默认值（promotion.tenant_loyalty:write；body=defaults 对象）
func NewPutLoyaltyDefaultsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutLoyaltyDefaultsLogic {
	return &PutLoyaltyDefaultsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PutLoyaltyDefaultsLogic) PutLoyaltyDefaults(req *types.PutLoyaltyDefaultsReq) (resp *types.PromotionResp, err error) {
	// todo: add your logic here and delete this line

	return
}
