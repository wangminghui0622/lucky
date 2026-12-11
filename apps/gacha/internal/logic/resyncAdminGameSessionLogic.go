package logic

import (
	"context"
	"errors"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/infinite"
	"lucky/apps/gacha/internal/match"
	"lucky/apps/gacha/internal/store"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/gamekit"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ResyncAdminGameSessionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResyncAdminGameSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResyncAdminGameSessionLogic {
	return &ResyncAdminGameSessionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ResyncAdminGameSession 按各玩法事实源重建 game_sessions 投影。
// 只有源状态与投影不一致时才更新，不改变业务状态。
func (l *ResyncAdminGameSessionLogic) ResyncAdminGameSession(in *gacha.ResyncAdminGameSessionRequest) (*gacha.ResyncAdminGameSessionResponse, error) {
	sessions := gamekit.NewSessionStore(l.svcCtx.DB)
	session, err := sessions.GetByID(l.ctx, in.SessionId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	var changed bool
	switch session.Mode {
	case "gashapon":
		changed, err = l.svcCtx.Store.ResyncGashaponSession(l.ctx, session.RequestID, session.State)
	case "infinite":
		changed, err = infinite.NewServer(l.svcCtx.DB).ResyncInfiniteSession(l.ctx, session.RequestID, session.State)
	case "match":
		changed, err = match.NewServer(l.svcCtx.DB).ResyncMatchSession(l.ctx, session.RequestID, session.State)
	default:
		return nil, status.Error(codes.Unimplemented, "该玩法暂不支持投影同步")
	}
	if err != nil {
		l.Logger.Errorf("resync game session %d: %v", in.SessionId, err)
		if errors.Is(err, gamekit.ErrNotFound) || errors.Is(err, store.ErrNotFound) {
			return nil, status.Error(codes.NotFound, "事实源会话不存在")
		}
		return nil, status.Error(codes.Internal, "同步投影失败")
	}
	updated, err := sessions.GetByID(l.ctx, in.SessionId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.ResyncAdminGameSessionResponse{
		Session: toAdminGameSession(updated, time.Now().Add(-30*time.Minute), false),
		Changed: changed,
	}, nil
}
