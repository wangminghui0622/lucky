package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type OpenConsoleAccountLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOpenConsoleAccountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenConsoleAccountLogic {
	return &OpenConsoleAccountLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *OpenConsoleAccountLogic) OpenConsoleAccount(in *ops.OpenConsoleAccountRequest) (*ops.OpenConsoleAccountReply, error) {
	// todo: add your logic here and delete this line

	return &ops.OpenConsoleAccountReply{}, nil
}
