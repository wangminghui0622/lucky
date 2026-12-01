package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateConsoleUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateConsoleUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateConsoleUserLogic {
	return &CreateConsoleUserLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreateConsoleUserLogic) CreateConsoleUser(in *identity.CreateConsoleUserReq) (*identity.ConsoleUser, error) {
	// todo: add your logic here and delete this line

	return &identity.ConsoleUser{}, nil
}
