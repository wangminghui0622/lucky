package gacha

import (
	"context"
	"strings"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/trade/trade"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type BuyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 购买抽赏（钱包同步出结果；外部支付返回支付参数）
func NewBuyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BuyLogic {
	return &BuyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BuyLogic) Buy(req *types.BuyReq) (*types.BuyResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(req.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.TradeRpc.Buy(l.ctx, &trade.BuyRequest{
		RequestId:        requestID,
		UserId:           userID,
		PoolId:           req.PoolId,
		Count:            req.Count,
		PaymentMethod:    paymentMethod(req.PaymentMethod),
		EngineSeed:       req.EngineSeed,
		UserCouponId:     req.UserCouponId,
		UseLoyaltyOffset: req.UseLoyaltyOffset,
	})
	if err != nil {
		return nil, err
	}
	return toBuyResp(resp.Order, resp.Payment), nil
}
