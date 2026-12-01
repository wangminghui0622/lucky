package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ConsoleLogoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewConsoleLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleLogoutLogic {
	return &ConsoleLogoutLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ConsoleLogoutLogic) ConsoleLogout(in *ops.ConsoleLogoutRequest) (*ops.ConsoleLogoutReply, error) {
	if in.SessionId == "" {
		return nil, status.Error(codes.InvalidArgument, "会话 ID 必填")
	}
	if err := l.svcCtx.SessionMgr.Logout(l.ctx, in.SessionId); err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &ops.ConsoleLogoutReply{Revoked: true}, nil
}
