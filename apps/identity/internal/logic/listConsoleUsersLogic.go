package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListConsoleUsersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListConsoleUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListConsoleUsersLogic {
	return &ListConsoleUsersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 控制台用户列表 ──
func (l *ListConsoleUsersLogic) ListConsoleUsers(in *identity.ListConsoleUsersReq) (*identity.ListConsoleUsersResp, error) {
	// todo: add your logic here and delete this line

	return &identity.ListConsoleUsersResp{}, nil
}
