// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutRolePermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 配置角色权限（authorization.role:write，整表替换）
func NewPutRolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutRolePermissionsLogic {
	return &PutRolePermissionsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PutRolePermissionsLogic) PutRolePermissions(req *types.PutRolePermissionsReq) (resp *types.Role, err error) {
	// todo: add your logic here and delete this line

	return
}
