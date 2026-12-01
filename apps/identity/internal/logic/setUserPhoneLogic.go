package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SetUserPhoneLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetUserPhoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetUserPhoneLogic {
	return &SetUserPhoneLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 手机号绑定（内部 RPC，无网关路由——绑定入口）──
func (l *SetUserPhoneLogic) SetUserPhone(in *identity.SetUserPhoneReq) (*identity.SetUserPhoneResp, error) {
	// todo: add your logic here and delete this line

	return &identity.SetUserPhoneResp{}, nil
}
