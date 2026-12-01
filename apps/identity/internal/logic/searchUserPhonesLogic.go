package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SearchUserPhonesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSearchUserPhonesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchUserPhonesLogic {
	return &SearchUserPhonesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SearchUserPhonesLogic) SearchUserPhones(in *identity.SearchUserPhonesReq) (*identity.SearchUserPhonesResp, error) {
	// todo: add your logic here and delete this line

	return &identity.SearchUserPhonesResp{}, nil
}
