package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type PutConsoleTabsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPutConsoleTabsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutConsoleTabsLogic {
	return &PutConsoleTabsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *PutConsoleTabsLogic) PutConsoleTabs(in *ops.PutConsoleTabsRequest) (*ops.ConsoleTabs, error) {
	// todo: add your logic here and delete this line

	return &ops.ConsoleTabs{}, nil
}
