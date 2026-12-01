package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type LoginWithPhoneCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginWithPhoneCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginWithPhoneCodeLogic {
	return &LoginWithPhoneCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *LoginWithPhoneCodeLogic) LoginWithPhoneCode(in *identity.LoginWithPhoneCodeReq) (*identity.LoginResp, error) {
	// todo: add your logic here and delete this line

	return &identity.LoginResp{}, nil
}
