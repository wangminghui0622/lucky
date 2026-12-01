package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/consoleauth"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsoleLogoutLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConsoleLogoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleLogoutLogic {
	return &ConsoleLogoutLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ConsoleLogoutLogic) ConsoleLogout(req *types.ConsoleLogoutReq) (*types.ConsoleLogoutResp, error) {
	sessionID := req.SessionId
	if sessionID == "" {
		if claims := consoleauth.ClaimsFrom(l.ctx); claims != nil {
			sessionID = claims.SessionID
		}
	}
	reply, err := l.svcCtx.OpsRpc.ConsoleLogout(l.ctx, &ops.ConsoleLogoutRequest{SessionId: sessionID})
	if err != nil {
		return nil, err
	}
	return &types.ConsoleLogoutResp{Revoked: reply.Revoked}, nil
}
