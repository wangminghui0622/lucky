package logic

import (
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/pkg/utils/gamekit"
)

// toAdminGameSession 把通用会话转换成后台展示结构。
func toAdminGameSession(session *gamekit.Session, cutoff time.Time, stuckOnly bool) *gacha.AdminGameSession {
	if session == nil {
		return nil
	}
	return &gacha.AdminGameSession{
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
		Stuck: stuckOnly ||
			(session.UpdatedAt.Before(cutoff) && !gamekit.IsTerminalSessionState(session.Mode, session.State)),
	}
}
