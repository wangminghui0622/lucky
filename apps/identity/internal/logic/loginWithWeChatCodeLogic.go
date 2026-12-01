package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginWithWeChatCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginWithWeChatCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginWithWeChatCodeLogic {
	return &LoginWithWeChatCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginWithWeChatCodeLogic) LoginWithWeChatCode(in *identity.LoginWithWeChatCodeReq) (*identity.LoginResp, error) {
	// todo: add your logic here and delete this line

	return &identity.LoginResp{}, nil
}
