package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserBindingsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserBindingsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserBindingsLogic {
	return &GetUserBindingsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetUserBindingsLogic) GetUserBindings(in *identity.GetUserBindingsReq) (*identity.UserBindings, error) {
	// todo: add your logic here and delete this line

	return &identity.UserBindings{}, nil
}
