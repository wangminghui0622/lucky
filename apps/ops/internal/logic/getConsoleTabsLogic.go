package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetConsoleTabsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetConsoleTabsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetConsoleTabsLogic {
	return &GetConsoleTabsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetConsoleTabsLogic) GetConsoleTabs(in *ops.GetConsoleTabsRequest) (*ops.ConsoleTabs, error) {
	if in.AccountId == 0 {
		return nil, status.Error(codes.InvalidArgument, "account_id 必填")
	}
	tenantID := defaultTenant(in.TenantId)
	record, err := l.svcCtx.TabStore.Get(l.ctx, tenantID, in.AccountId)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &ops.ConsoleTabs{Tabs: []*ops.ConsoleTab{}}
	if record == nil {
		return out, nil
	}
	out.ActivePath = record.ActivePath
	for _, tab := range record.Tabs {
		out.Tabs = append(out.Tabs, &ops.ConsoleTab{Path: tab.Path, TitleKey: tab.TitleKey})
	}
	return out, nil
}
