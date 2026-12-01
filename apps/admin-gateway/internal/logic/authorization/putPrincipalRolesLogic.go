// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutPrincipalRolesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 配置主体角色（authorization.role:write，乐观锁）
func NewPutPrincipalRolesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutPrincipalRolesLogic {
	return &PutPrincipalRolesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PutPrincipalRolesLogic) PutPrincipalRoles(req *types.PutPrincipalRolesReq) (resp *types.PrincipalRoles, err error) {
	// todo: add your logic here and delete this line

	return
}
