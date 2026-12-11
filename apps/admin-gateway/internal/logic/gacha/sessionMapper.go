package gacha

import (
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"
)

func toGameSessionItem(session *gacha.AdminGameSession) types.AdminGameSessionItem {
	if session == nil {
		return types.AdminGameSessionItem{}
	}
	return types.AdminGameSessionItem{
		Id:        session.Id,
		Mode:      session.Mode,
		RequestId: session.RequestId,
		UserId:    session.UserId,
		PoolId:    session.PoolId,
		State:     session.State,
		StateBlob: session.StateBlob,
		Version:   session.Version,
		CreatedAt: session.CreatedAt,
		UpdatedAt: session.UpdatedAt,
		Stuck:     session.Stuck,
	}
}
