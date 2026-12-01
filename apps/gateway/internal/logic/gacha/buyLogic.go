// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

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

func (l *BuyLogic) Buy(req *types.BuyReq) (resp *types.BuyResp, err error) {
	// todo: add your logic here and delete this line

	return
}
