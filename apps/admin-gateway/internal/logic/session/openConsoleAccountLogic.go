// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type OpenConsoleAccountLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 开通控制台账号（identity.console_account:create）
func NewOpenConsoleAccountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenConsoleAccountLogic {
	return &OpenConsoleAccountLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *OpenConsoleAccountLogic) OpenConsoleAccount(req *types.OpenConsoleAccountReq) (resp *types.OpenConsoleAccountResp, err error) {
	// todo: add your logic here and delete this line

	return
}
