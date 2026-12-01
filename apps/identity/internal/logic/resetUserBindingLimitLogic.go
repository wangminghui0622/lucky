package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResetUserBindingLimitLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResetUserBindingLimitLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetUserBindingLimitLogic {
	return &ResetUserBindingLimitLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ResetUserBindingLimitLogic) ResetUserBindingLimit(in *identity.ResetUserBindingLimitReq) (*identity.ResetUserBindingLimitResp, error) {
	// todo: add your logic here and delete this line

	return &identity.ResetUserBindingLimitResp{}, nil
}
