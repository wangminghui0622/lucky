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

type PutConsoleTabsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPutConsoleTabsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutConsoleTabsLogic {
	return &PutConsoleTabsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PutConsoleTabsLogic) PutConsoleTabs(req *types.PutConsoleTabsReq) (*types.ConsoleTabsResp, error) {
	claims := consoleauth.ClaimsFrom(l.ctx)
	if claims == nil {
		return nil, errors.New("缺少会话")
	}
	tabs := make([]*ops.ConsoleTab, 0, len(req.Tabs))
	for _, tab := range req.Tabs {
		tabs = append(tabs, &ops.ConsoleTab{Path: tab.Path, TitleKey: tab.TitleKey})
	}
	reply, err := l.svcCtx.OpsRpc.PutConsoleTabs(l.ctx, &ops.PutConsoleTabsRequest{
		TenantId: claims.TenantID, AccountId: claims.ActorID, Tabs: tabs, ActivePath: req.ActivePath,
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
