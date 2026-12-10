package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListGameModesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListGameModesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListGameModesLogic {
	return &ListGameModesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListGameModesLogic) ListGameModes() (*types.ListGameModesResp, error) {
	resp, err := l.svcCtx.GachaRpc.ListAdminGameModes(l.ctx, &gacha.ListAdminGameModesRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.ListGameModesResp{List: []types.GameModeItem{}}
	for _, mode := range resp.Modes {
		item := types.GameModeItem{
			Code:           mode.Code,
			NameZh:         mode.NameZh,
			NameEn:         mode.NameEn,
			InitialState:   mode.InitialState,
			TerminalStates: mode.TerminalStates,
		}
		for _, state := range mode.States {
			item.States = append(item.States, types.GameModeStateItem{
				State:  state.State,
				NameZh: state.NameZh,
				NameEn: state.NameEn,
			})
		}
		out.List = append(out.List, item)
	}
	return out, nil
}
