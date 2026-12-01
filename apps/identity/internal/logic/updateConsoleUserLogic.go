package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateConsoleUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateConsoleUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateConsoleUserLogic {
	return &UpdateConsoleUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateConsoleUserLogic) UpdateConsoleUser(in *identity.UpdateConsoleUserReq) (*identity.ConsoleUser, error) {
	// todo: add your logic here and delete this line

	return &identity.ConsoleUser{}, nil
}
