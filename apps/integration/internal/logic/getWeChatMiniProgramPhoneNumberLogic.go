package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWeChatMiniProgramPhoneNumberLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetWeChatMiniProgramPhoneNumberLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWeChatMiniProgramPhoneNumberLogic {
	return &GetWeChatMiniProgramPhoneNumberLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetWeChatMiniProgramPhoneNumberLogic) GetWeChatMiniProgramPhoneNumber(in *integration.GetWeChatMiniProgramPhoneNumberReq) (*integration.GetWeChatMiniProgramPhoneNumberResp, error) {
	if in == nil {
		return nil, mapWeChatError(errWeChatInvalid)
	}
	phone, country, err := wechatMiniPhoneNumber(l.ctx, l.svcCtx, in.PhoneCode)
	if err != nil {
		return nil, mapWeChatError(err)
	}
	return &integration.GetWeChatMiniProgramPhoneNumberResp{PhoneNumber: phone, CountryCode: country}, nil
}
