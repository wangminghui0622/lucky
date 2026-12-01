// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package assets

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPaymentRouteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 读取支付路由（payment.route:read）
func NewGetPaymentRouteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPaymentRouteLogic {
	return &GetPaymentRouteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPaymentRouteLogic) GetPaymentRoute(req *types.GetPaymentRouteReq) (resp *types.PaymentRouteResp, err error) {
	// todo: add your logic here and delete this line

	return
}
