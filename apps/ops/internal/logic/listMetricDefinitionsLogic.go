package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMetricDefinitionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListMetricDefinitionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMetricDefinitionsLogic {
	return &ListMetricDefinitionsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListMetricDefinitionsLogic) ListMetricDefinitions(in *ops.ListMetricDefinitionsRequest) (*ops.ListMetricDefinitionsReply, error) {
	tenant := authzTenant(l.ctx)
	var rows []struct {
		MetricCode      string `gorm:"column:metric_code"`
		Title           string `gorm:"column:title"`
		StandardMetric  uint32 `gorm:"column:standard_metric"`
		ValueKind       uint32 `gorm:"column:value_kind"`
		SupportedGrains string `gorm:"column:supported_grains"`
		DimensionCode   string `gorm:"column:dimension_code"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT m.metric_code, m.title, m.standard_metric, m.value_kind,
		m.supported_grains, d.dimension_code
		FROM reporting_metric_definition m
		JOIN reporting_metric_dimension d ON d.tenant_id=m.tenant_id AND d.metric_code=m.metric_code
		WHERE m.tenant_id=? AND m.status=? ORDER BY m.metric_code, d.dimension_code`,
		tenant, ReportingMetricStatusEnabled).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListMetricDefinitionsReply{Metrics: make([]*ops.MetricDefinition, 0)}
	for _, row := range rows {
		if len(out.Metrics) == 0 || out.Metrics[len(out.Metrics)-1].MetricCode != row.MetricCode {
			definition := &ops.MetricDefinition{
				MetricCode: row.MetricCode, Title: row.Title,
				StandardMetric: ops.StandardMetric(row.StandardMetric),
				ValueKind:      ops.MetricValueKind(row.ValueKind),
			}
			if dashboardGrainSupported(row.SupportedGrains, ops.TimeGrain_TIME_GRAIN_HOUR) {
				definition.SupportedGrains = append(definition.SupportedGrains, ops.TimeGrain_TIME_GRAIN_HOUR)
			}
			if dashboardGrainSupported(row.SupportedGrains, ops.TimeGrain_TIME_GRAIN_DAY) {
				definition.SupportedGrains = append(definition.SupportedGrains, ops.TimeGrain_TIME_GRAIN_DAY)
			}
			if dashboardGrainSupported(row.SupportedGrains, ops.TimeGrain_TIME_GRAIN_MONTH) {
				definition.SupportedGrains = append(definition.SupportedGrains, ops.TimeGrain_TIME_GRAIN_MONTH)
			}
			out.Metrics = append(out.Metrics, definition)
		}
		last := out.Metrics[len(out.Metrics)-1]
		last.DimensionCodes = append(last.DimensionCodes, row.DimensionCode)
	}
	return out, nil
}
