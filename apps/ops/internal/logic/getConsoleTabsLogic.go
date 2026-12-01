package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConsoleTabsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetConsoleTabsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConsoleTabsLogic {
	return &GetConsoleTabsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 页签（按控制台账号持久化，登录后恢复）
func (l *GetConsoleTabsLogic) GetConsoleTabs(in *ops.GetConsoleTabsRequest) (*ops.ConsoleTabs, error) {
	// todo: add your logic here and delete this line

	return &ops.ConsoleTabs{}, nil
}
