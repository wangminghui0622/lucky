package gacha

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
)

type OrderLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 订单查询（外部支付短轮询）
func NewOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OrderLogic {
	return &OrderLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OrderLogic) Order(req *types.OrderReq) (*types.BuyResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.TradeRpc.GetOrder(l.ctx, &trade.GetOrderRequest{
		RequestId: req.RequestId,
		UserId:    userID,
	})
	if err != nil {
		return nil, err
	}
	return toBuyResp(resp.Order, nil), nil
}
