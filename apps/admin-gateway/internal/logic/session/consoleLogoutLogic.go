// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsoleLogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 退出登录（吊销指定会话）
func NewConsoleLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleLogoutLogic {
	return &ConsoleLogoutLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ConsoleLogoutLogic) ConsoleLogout(req *types.ConsoleLogoutReq) (resp *types.ConsoleLogoutResp, err error) {
	// todo: add your logic here and delete this line

	return
}
