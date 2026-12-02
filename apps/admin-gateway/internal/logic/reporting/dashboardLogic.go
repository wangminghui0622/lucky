package reporting

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func reportingTenant(ctx context.Context) uint64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

type ListMetricDefinitionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListMetricDefinitionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMetricDefinitionsLogic {
	return &ListMetricDefinitionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListMetricDefinitionsLogic) List() (*types.ListMetricDefinitionsResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListMetricDefinitions(l.ctx, &ops.ListMetricDefinitionsRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.ListMetricDefinitionsResp{Metrics: make([]types.MetricDefinitionResp, 0, len(reply.Metrics))}
	for _, metric := range reply.Metrics {
		out.Metrics = append(out.Metrics, toMetricDefinition(metric))
	}
	return out, nil
}

type SaveDashboardLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewSaveDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDashboardLogic {
	return &SaveDashboardLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *SaveDashboardLogic) Save(req *types.SaveDashboardReq) (*types.DashboardResp, error) {
	dashboardID, _ := strconv.ParseUint(req.DashboardId, 10, 64)
	expectedVersion, _ := strconv.ParseUint(req.ExpectedVersion, 10, 64)
	dashboard, err := l.svcCtx.OpsRpc.SaveDashboard(l.ctx, &ops.SaveDashboardRequest{
		DashboardId: dashboardID, ExpectedVersion: expectedVersion, DashboardCode: req.DashboardCode,
		Title: req.Title, Widgets: parseDashboardWidgets(req.Widgets), TenantId: reportingTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := toDashboard(dashboard)
	return &out, nil
}

type GetDashboardLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetDashboardLogic {
	return &GetDashboardLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetDashboardLogic) Get(req *types.GetDashboardReq) (*types.DashboardResp, error) {
	dashboard, err := l.svcCtx.OpsRpc.GetDashboard(l.ctx, &ops.GetDashboardRequest{
		DashboardId: uint64(req.DashboardId), TenantId: reportingTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := toDashboard(dashboard)
	return &out, nil
}

type PublishDashboardLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishDashboardLogic {
	return &PublishDashboardLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PublishDashboardLogic) Publish(req *types.PublishDashboardReq) (*types.DashboardResp, error) {
	expectedVersion, _ := strconv.ParseUint(req.ExpectedVersion, 10, 64)
	dashboard, err := l.svcCtx.OpsRpc.PublishDashboard(l.ctx, &ops.PublishDashboardRequest{
		DashboardId: uint64(req.DashboardId), ExpectedVersion: expectedVersion, TenantId: reportingTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := toDashboard(dashboard)
	return &out, nil
}

type QueryDashboardLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewQueryDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDashboardLogic {
	return &QueryDashboardLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *QueryDashboardLogic) Query(req *types.QueryDashboardReq) (*types.QueryDashboardResp, error) {
	from, err := parseTimestamp(req.From)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid from")
	}
	to, err := parseTimestamp(req.To)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "invalid to")
	}
	reply, err := l.svcCtx.OpsRpc.QueryDashboard(l.ctx, &ops.QueryDashboardRequest{
		DashboardId: uint64(req.DashboardId), ProviderCode: req.ProviderCode,
		ExternalAccountId: req.ExternalAccountId, From: from, To: to,
		DimensionValues: req.DimensionValues, MaxDataPoints: req.MaxDataPoints,
		SkipCache: req.SkipCache, TenantId: reportingTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := &types.QueryDashboardResp{
		Dashboard: toDashboard(reply.Dashboard), CacheHit: reply.CacheHit,
		Results: make([]types.WidgetQueryResultResp, 0, len(reply.Results)),
	}
	if reply.GeneratedAt != nil {
		out.GeneratedAt = reply.GeneratedAt.AsTime().Format("2006-01-02T15:04:05Z07:00")
	}
	for _, result := range reply.Results {
		out.Results = append(out.Results, toWidgetQueryResult(result))
	}
	return out, nil
}
