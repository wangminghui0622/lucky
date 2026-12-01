package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsoleLoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewConsoleLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleLoginLogic {
	return &ConsoleLoginLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 会话（ConsoleSessionService）
func (l *ConsoleLoginLogic) ConsoleLogin(in *ops.ConsoleLoginRequest) (*ops.ConsoleLoginReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ConsoleLoginReply{}, nil
}
