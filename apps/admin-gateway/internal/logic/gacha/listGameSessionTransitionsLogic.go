package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListGameSessionTransitionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListGameSessionTransitionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGameSessionTransitionsLogic {
	return &ListGameSessionTransitionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListGameSessionTransitionsLogic) ListGameSessionTransitions(req *types.ListGameSessionTransitionsReq) (*types.ListGameSessionTransitionsResp, error) {
	resp, err := l.svcCtx.GachaRpc.ListAdminGameSessionTransitions(l.ctx, &gacha.ListAdminGameSessionTransitionsRequest{
		Mode:      req.Mode,
		SessionId: req.SessionId,
		Limit:     req.Limit,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListGameSessionTransitionsResp{List: []types.GameSessionTransitionItem{}}
	for _, row := range resp.Transitions {
		out.List = append(out.List, types.GameSessionTransitionItem{
			Id:        row.Id,
			Mode:      row.Mode,
			SessionId: row.SessionId,
			RequestId: row.RequestId,
			FromState: row.FromState,
			ToState:   row.ToState,
			Event:     row.Event,
			Actor:     row.Actor,
			CreatedAt: row.CreatedAt,
		})
	}
	return out, nil
}
