package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsoleRefreshLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConsoleRefreshLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleRefreshLogic {
	return &ConsoleRefreshLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ConsoleRefreshLogic) ConsoleRefresh(req *types.ConsoleRefreshReq) (*types.ConsoleSessionTokens, error) {
	tokens, err := l.svcCtx.OpsRpc.ConsoleRefresh(l.ctx, &ops.ConsoleRefreshRequest{
		RefreshToken: req.RefreshToken, ClientFingerprint: req.ClientFingerprint,
	})
	if err != nil {
		return nil, err
	}
	out := toSessionTokens(tokens)
	return &out, nil
}
