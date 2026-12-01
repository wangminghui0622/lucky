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
	return &GetWeChatMiniProgramPhoneNumberLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetWeChatMiniProgramPhoneNumberLogic) GetWeChatMiniProgramPhoneNumber(in *integration.GetWeChatMiniProgramPhoneNumberReq) (*integration.GetWeChatMiniProgramPhoneNumberResp, error) {
	// todo: add your logic here and delete this line

	return &integration.GetWeChatMiniProgramPhoneNumberResp{}, nil
}
