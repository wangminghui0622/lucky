package logic

import (
	"context"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/gamekit"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAdminGameSessionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminGameSessionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminGameSessionsLogic {
	return &ListAdminGameSessionsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListAdminGameSessions 查询通用玩法会话，供后台状态中心和卡单筛选使用。
func (l *ListAdminGameSessionsLogic) ListAdminGameSessions(in *gacha.ListAdminGameSessionsRequest) (*gacha.ListAdminGameSessionsResponse, error) {
	limit := pageSize(in.PageSize)
	offset := (int(in.Page) - 1) * limit
	if in.Page <= 0 {
		offset = 0
	}
	var state *int32
	if in.State >= 0 {
		value := in.State
		state = &value
	}
	stuckMinutes := in.StuckMinutes
	if stuckMinutes <= 0 {
		stuckMinutes = 30
	}
	if stuckMinutes > 7*24*60 {
		stuckMinutes = 7 * 24 * 60
	}
	cutoff := time.Now().Add(-time.Duration(stuckMinutes) * time.Minute)

	store := gamekit.NewSessionStore(l.svcCtx.DB)
	page, err := store.List(l.ctx, gamekit.SessionFilter{
		Mode:          in.Mode,
		State:         state,
		RequestID:     in.RequestId,
		UserID:        in.UserId,
		PoolID:        in.PoolId,
		StuckOnly:     in.StuckOnly,
		UpdatedBefore: cutoff,
		Offset:        offset,
		Limit:         limit,
	})
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListAdminGameSessionsResponse{Total: page.Total}
	for i := range page.Sessions {
		session := &page.Sessions[i]
		out.Sessions = append(out.Sessions, &gacha.AdminGameSession{
			Id:        session.ID,
			Mode:      session.Mode,
			RequestId: session.RequestID,
			UserId:    session.UserID,
			PoolId:    session.PoolID,
			State:     session.State,
			StateBlob: string(session.Blob),
			Version:   session.Version,
			CreatedAt: session.CreatedAt.Unix(),
			UpdatedAt: session.UpdatedAt.Unix(),
			Stuck: in.StuckOnly ||
				(session.UpdatedAt.Before(cutoff) && !gamekit.IsTerminalSessionState(session.Mode, session.State)),
		})
	}
	return out, nil
}
