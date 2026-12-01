package session

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsoleLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConsoleLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsoleLoginLogic {
	return &ConsoleLoginLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ConsoleLoginLogic) ConsoleLogin(req *types.ConsoleLoginReq) (*types.ConsoleLoginResp, error) {
	reply, err := l.svcCtx.OpsRpc.ConsoleLogin(l.ctx, &ops.ConsoleLoginRequest{
		TenantId: req.TenantId, Username: req.Username, Password: req.Password,
		OtpCode: req.OtpCode, ClientFingerprint: req.ClientFingerprint, LoginTicket: req.LoginTicket,
	})
	if err != nil {
		return nil, err
	}
	return &types.ConsoleLoginResp{
		Session:       toSessionTokens(reply.Session),
		TotpChallenge: toTotpChallenge(reply.TotpChallenge),
	}, nil
}
