package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/gamekit"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAdminGameModesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminGameModesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminGameModesLogic {
	return &ListAdminGameModesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListAdminGameModes 返回状态中心可展示的玩法与状态字典。
func (l *ListAdminGameModesLogic) ListAdminGameModes(_ *gacha.ListAdminGameModesRequest) (*gacha.ListAdminGameModesResponse, error) {
	infos := gamekit.ModeInfos()
	out := &gacha.ListAdminGameModesResponse{}
	for _, info := range infos {
		mode := &gacha.AdminGameMode{
			Code:           info.Code,
			NameZh:         info.NameZH,
			NameEn:         info.NameEN,
			InitialState:   info.InitialState,
			TerminalStates: info.TerminalStates,
		}
		for _, state := range info.States {
			mode.States = append(mode.States, &gacha.AdminGameModeState{
				State:  state.Code,
				NameZh: state.NameZH,
				NameEn: state.NameEN,
			})
		}
		out.Modes = append(out.Modes, mode)
	}
	return out, nil
}
