// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package assets

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutPaymentRouteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 配置支付路由（payment.route:write；expectedVersion CAS + 审计）
func NewPutPaymentRouteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutPaymentRouteLogic {
	return &PutPaymentRouteLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PutPaymentRouteLogic) PutPaymentRoute(req *types.PutPaymentRouteReq) (resp *types.PaymentRouteResp, err error) {
	// todo: add your logic here and delete this line

	return
}
