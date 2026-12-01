package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResetConsoleTotpLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResetConsoleTotpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResetConsoleTotpLogic {
	return &ResetConsoleTotpLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ResetConsoleTotpLogic) ResetConsoleTotp(in *ops.ResetConsoleTotpRequest) (*ops.ResetConsoleTotpReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ResetConsoleTotpReply{}, nil
}
