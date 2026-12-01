package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetThirdPartyIdentityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetThirdPartyIdentityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetThirdPartyIdentityLogic {
	return &GetThirdPartyIdentityLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetThirdPartyIdentityLogic) GetThirdPartyIdentity(in *identity.GetThirdPartyIdentityReq) (*identity.GetThirdPartyIdentityResp, error) {
	// todo: add your logic here and delete this line

	return &identity.GetThirdPartyIdentityResp{}, nil
}
