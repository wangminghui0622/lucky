package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/gamekit"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAdminGameSessionTransitionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminGameSessionTransitionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminGameSessionTransitionsLogic {
	return &ListAdminGameSessionTransitionsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListAdminGameSessionTransitions 返回某个会话的状态迁移历史。
func (l *ListAdminGameSessionTransitionsLogic) ListAdminGameSessionTransitions(in *gacha.ListAdminGameSessionTransitionsRequest) (*gacha.ListAdminGameSessionTransitionsResponse, error) {
	store := gamekit.NewSessionStore(l.svcCtx.DB)
	rows, err := store.ListTransitions(l.ctx, in.Mode, in.SessionId, int(in.Limit))
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListAdminGameSessionTransitionsResponse{}
	for _, row := range rows {
		out.Transitions = append(out.Transitions, &gacha.AdminGameSessionTransition{
			Id:        row.ID,
			Mode:      row.Mode,
			SessionId: row.SessionID,
			RequestId: row.RequestID,
			FromState: row.FromState,
			ToState:   row.ToState,
			Event:     row.Event,
			Actor:     row.Actor,
			CreatedAt: row.CreatedAt.Unix(),
		})
	}
	return out, nil
}
