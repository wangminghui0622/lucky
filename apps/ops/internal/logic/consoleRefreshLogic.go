package logic

import (
	"context"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ConsoleRefreshLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewConsoleRefreshLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleRefreshLogic {
	return &ConsoleRefreshLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ConsoleRefreshLogic) ConsoleRefresh(in *ops.ConsoleRefreshRequest) (*ops.ConsoleSessionTokens, error) {
	if in.RefreshToken == "" || in.ClientFingerprint == "" {
		return nil, status.Error(codes.InvalidArgument, "refresh 令牌与客户端指纹必填")
	}
	pair, err := l.svcCtx.SessionMgr.Refresh(l.ctx, in.RefreshToken, in.ClientFingerprint)
	if err == core.ErrInvalidRefreshToken {
		return nil, status.Error(codes.Unauthenticated, "refresh 令牌无效")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toTokens(pair), nil
}
