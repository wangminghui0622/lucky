package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResolveGameSessionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewResolveGameSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveGameSessionLogic {
	return &ResolveGameSessionLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ResolveGameSessionLogic) ResolveGameSession(req *types.ResolveGameSessionReq) (*types.ResolveGameSessionResp, error) {
	resp, err := l.svcCtx.GachaRpc.ResolveAdminGameSession(l.ctx, &gacha.ResolveAdminGameSessionRequest{
		SessionId: req.SessionId,
		Action:    req.Action,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ResolveGameSessionResp{Changed: resp.Changed}
	if resp.Session != nil {
		out.Session = types.AdminGameSessionItem{
			Id:        resp.Session.Id,
			Mode:      resp.Session.Mode,
			RequestId: resp.Session.RequestId,
			UserId:    resp.Session.UserId,
			PoolId:    resp.Session.PoolId,
			State:     resp.Session.State,
			StateBlob: resp.Session.StateBlob,
			Version:   resp.Session.Version,
			CreatedAt: resp.Session.CreatedAt,
			UpdatedAt: resp.Session.UpdatedAt,
			Stuck:     resp.Session.Stuck,
		}
	}
	return out, nil
}
