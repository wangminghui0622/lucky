package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListInviteRecordsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListInviteRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListInviteRecordsLogic {
	return &ListInviteRecordsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListInviteRecordsLogic) ListInviteRecords(in *identity.ListInviteRecordsReq) (*identity.ListInviteRecordsResp, error) {
	// todo: add your logic here and delete this line

	return &identity.ListInviteRecordsResp{}, nil
}
