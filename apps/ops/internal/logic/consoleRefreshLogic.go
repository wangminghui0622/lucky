package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsoleRefreshLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewConsoleRefreshLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleRefreshLogic {
	return &ConsoleRefreshLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ConsoleRefreshLogic) ConsoleRefresh(in *ops.ConsoleRefreshRequest) (*ops.ConsoleSessionTokens, error) {
	// todo: add your logic here and delete this line

	return &ops.ConsoleSessionTokens{}, nil
}
