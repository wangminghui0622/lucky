// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsolePermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 当前有效权限
func NewConsolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsolePermissionsLogic {
	return &ConsolePermissionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConsolePermissionsLogic) ConsolePermissions() (resp *types.ListEffectiveGrantsResp, err error) {
	// todo: add your logic here and delete this line

	return
}
