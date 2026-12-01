package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRoleMembersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRoleMembersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRoleMembersLogic {
	return &ListRoleMembersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListRoleMembersLogic) ListRoleMembers(in *ops.ListRoleMembersRequest) (*ops.ListRoleMembersReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ListRoleMembersReply{}, nil
}
