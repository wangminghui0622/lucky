package session

import (
	"context"
	"errors"

	"lucky/apps/admin-gateway/internal/consoleauth"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetConsoleTabsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetConsoleTabsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConsoleTabsLogic {
	return &GetConsoleTabsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetConsoleTabsLogic) GetConsoleTabs() (*types.ConsoleTabsResp, error) {
	claims := consoleauth.ClaimsFrom(l.ctx)
	if claims == nil {
		return nil, errors.New("缺少会话")
	}
	reply, err := l.svcCtx.OpsRpc.GetConsoleTabs(l.ctx, &ops.GetConsoleTabsRequest{
		TenantId: claims.TenantID, AccountId: claims.ActorID,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ConsoleTabsResp{ActivePath: reply.ActivePath, Tabs: make([]types.ConsoleTab, 0, len(reply.Tabs))}
	for _, tab := range reply.Tabs {
		if tab != nil {
			out.Tabs = append(out.Tabs, types.ConsoleTab{Path: tab.Path, TitleKey: tab.TitleKey})
		}
	}
	return out, nil
}
