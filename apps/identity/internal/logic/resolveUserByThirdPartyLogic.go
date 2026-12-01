package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResolveUserByThirdPartyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResolveUserByThirdPartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveUserByThirdPartyLogic {
	return &ResolveUserByThirdPartyLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ResolveUserByThirdPartyLogic) ResolveUserByThirdParty(in *identity.ResolveUserByThirdPartyReq) (*identity.ResolveUserByThirdPartyResp, error) {
	// todo: add your logic here and delete this line

	return &identity.ResolveUserByThirdPartyResp{}, nil
}
