package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ExchangeWeChatCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewExchangeWeChatCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExchangeWeChatCodeLogic {
	return &ExchangeWeChatCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ExchangeWeChatCodeLogic) ExchangeWeChatCode(in *integration.ExchangeWeChatCodeReq) (*integration.ExchangeWeChatCodeResp, error) {
	// todo: add your logic here and delete this line

	return &integration.ExchangeWeChatCodeResp{}, nil
}
