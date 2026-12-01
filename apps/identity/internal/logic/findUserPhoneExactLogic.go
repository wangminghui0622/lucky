package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type FindUserPhoneExactLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFindUserPhoneExactLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindUserPhoneExactLogic {
	return &FindUserPhoneExactLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *FindUserPhoneExactLogic) FindUserPhoneExact(in *identity.FindUserPhoneExactReq) (*identity.FindUserPhoneExactResp, error) {
	// todo: add your logic here and delete this line

	return &identity.FindUserPhoneExactResp{}, nil
}
