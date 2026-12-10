package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"
	"lucky/pkg/utils/pagination"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListGameSessionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListGameSessionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGameSessionsLogic {
	return &ListGameSessionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

// ListGameSessions 查询通用玩法会话，支持卡单筛选。
func (l *ListGameSessionsLogic) ListGameSessions(req *types.ListGameSessionsReq) (*types.ListGameSessionsResp, error) {
	page, size := pagination.NormalizeInt(req.Page, req.PageSize, 20)
	state := req.State
	if state == 0 {
		state = -1
	}
	resp, err := l.svcCtx.GachaRpc.ListAdminGameSessions(l.ctx, &gacha.ListAdminGameSessionsRequest{
		Page:         int32(page),
		PageSize:     int32(size),
		Mode:         req.Mode,
		State:        state,
		RequestId:    req.RequestId,
		UserId:       req.UserId,
		PoolId:       req.PoolId,
		StuckOnly:    req.StuckOnly,
		StuckMinutes: req.StuckMinutes,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListGameSessionsResp{List: []types.AdminGameSessionItem{}, Total: resp.Total}
	for _, session := range resp.Sessions {
		out.List = append(out.List, types.AdminGameSessionItem{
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
		})
	}
	return out, nil
}
