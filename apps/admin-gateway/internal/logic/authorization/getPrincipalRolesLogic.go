// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPrincipalRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查看主体角色（authorization.role:read）
func NewGetPrincipalRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPrincipalRolesLogic {
	return &GetPrincipalRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPrincipalRolesLogic) GetPrincipalRoles(req *types.GetPrincipalRolesReq) (resp *types.PrincipalRoles, err error) {
	// todo: add your logic here and delete this line

	return
}
