package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateUserFinanceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateUserFinanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateUserFinanceLogic {
	return &UpdateUserFinanceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpdateUserFinanceLogic) UpdateUserFinance(in *identity.UpdateUserFinanceReq) (*identity.UserFinance, error) {
	// todo: add your logic here and delete this line

	return &identity.UserFinance{}, nil
}
