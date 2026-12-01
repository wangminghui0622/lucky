package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type QuoteCheckoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQuoteCheckoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuoteCheckoutLogic {
	return &QuoteCheckoutLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QuoteCheckout 报价试算：券/积分抵扣/活动宝箱资格全抵计算 + 落 OPEN 报价锁（幂等 uk request_id：撞键读回原报价）
func (l *QuoteCheckoutLogic) QuoteCheckout(in *marketing.QuoteCheckoutReq) (*marketing.QuoteCheckoutResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.QuoteCheckoutResp{}, nil
}
