package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type LinkThirdPartyIdentityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLinkThirdPartyIdentityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LinkThirdPartyIdentityLogic {
	return &LinkThirdPartyIdentityLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 第三方身份（Link 为内部 RPC，无网关路由；登录靠 Resolve）──
func (l *LinkThirdPartyIdentityLogic) LinkThirdPartyIdentity(in *identity.LinkThirdPartyIdentityReq) (*identity.LinkThirdPartyIdentityResp, error) {
	// todo: add your logic here and delete this line

	return &identity.LinkThirdPartyIdentityResp{}, nil
}
