package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConsoleUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetConsoleUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConsoleUserLogic {
	return &GetConsoleUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetConsoleUserLogic) GetConsoleUser(in *identity.GetConsoleUserReq) (*identity.ConsoleUser, error) {
	// todo: add your logic here and delete this line

	return &identity.ConsoleUser{}, nil
}
