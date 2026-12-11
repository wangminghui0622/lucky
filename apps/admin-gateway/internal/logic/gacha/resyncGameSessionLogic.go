package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResyncGameSessionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewResyncGameSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResyncGameSessionLogic {
	return &ResyncGameSessionLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ResyncGameSessionLogic) ResyncGameSession(req *types.ResyncGameSessionReq) (*types.ResyncGameSessionResp, error) {
	resp, err := l.svcCtx.GachaRpc.ResyncAdminGameSession(l.ctx, &gacha.ResyncAdminGameSessionRequest{
		SessionId: req.SessionId,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ResyncGameSessionResp{Changed: resp.Changed}
	out.Session = toGameSessionItem(resp.Session)
	return out, nil
}
