package logic

import (
	"context"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type QueryDashboardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryDashboardLogic {
	return &QueryDashboardLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *QueryDashboardLogic) QueryDashboard(in *ops.QueryDashboardRequest) (*ops.QueryDashboardReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	if in.DashboardId == 0 {
		return nil, status.Error(codes.InvalidArgument, "dashboardId required")
	}
	dashboard, err := loadDashboard(l.ctx, l.svcCtx, tenant, in.DashboardId)
	if err != nil {
		return nil, err
	}
	if dashboard.Status != ops.DashboardStatus_DASHBOARD_STATUS_PUBLISHED {
		return nil, status.Error(codes.FailedPrecondition, "dashboard not published")
	}
	from := time.Now().Add(-24 * time.Hour)
	to := time.Now()
	if in.From != nil {
		from = in.From.AsTime()
	}
	if in.To != nil {
		to = in.To.AsTime()
	}
	if !to.After(from) {
		return nil, status.Error(codes.InvalidArgument, "invalid time range")
	}
	maxPoints := int(in.MaxDataPoints)
	if maxPoints <= 0 {
		maxPoints = 500
	}
	if maxPoints > 2000 {
		maxPoints = 2000
	}
	out := &ops.QueryDashboardReply{
		Dashboard: dashboard, GeneratedAt: timestamppb.Now(), CacheHit: false,
		Results: make([]*ops.WidgetQueryResult, 0, len(dashboard.Widgets)),
	}
	for _, widget := range dashboard.Widgets {
		var definition struct {
			StandardMetric  uint32 `gorm:"column:standard_metric"`
			SupportedGrains string `gorm:"column:supported_grains"`
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("reporting_metric_definition").
			Select("standard_metric, supported_grains").
			Where("tenant_id = ? AND metric_code = ? AND status = ?", tenant, widget.MetricCode, ReportingMetricStatusEnabled).
			Limit(1).
			Scan(&definition).Error; err != nil {
			return nil, err
		}
		if definition.StandardMetric == 0 {
			return nil, status.Errorf(codes.InvalidArgument, "metric %s not found", widget.MetricCode)
		}
		seconds := dashboardGrainSeconds(widget.Grain)
		if seconds == 0 {
			return nil, status.Errorf(codes.InvalidArgument, "widget %s grain invalid", widget.WidgetCode)
		}
		dimensionValue := "all"
		if widget.DimensionCode != "all" {
			dimensionValue = in.DimensionValues[widget.DimensionCode]
			if dimensionValue == "" {
				return nil, status.Errorf(codes.InvalidArgument, "dimension %s required", widget.DimensionCode)
			}
		}
		fromUnix := from.UTC().Unix() / seconds * seconds
		if from.UTC().Unix()%seconds != 0 {
			fromUnix += seconds
		}
		toUnix := to.UTC().Unix() / seconds * seconds
		if to.UTC().Unix()%seconds != 0 {
			toUnix += seconds
		}
		truncated := false
		if int64(maxPoints)*seconds < toUnix-fromUnix {
			fromUnix = toUnix - int64(maxPoints)*seconds
			truncated = true
		}
		var buckets []struct {
			BucketStart time.Time `gorm:"column:bucket_start"`
			Currency    string    `gorm:"column:currency"`
			Value       int64     `gorm:"column:value"`
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("reporting_metric_bucket").
			Select("bucket_start, currency, value").
			Where(`tenant_id = ? AND provider_code = ? AND external_account_id = ? AND standard_metric = ?
				AND bucket_seconds = ? AND dimension_key = ? AND bucket_start >= ? AND bucket_start < ?`,
				tenant, in.ProviderCode, in.ExternalAccountId, definition.StandardMetric,
				seconds, dimensionValue, time.Unix(fromUnix, 0).UTC(), time.Unix(toUnix, 0).UTC()).
			Order("bucket_start").
			Limit(maxPoints).
			Scan(&buckets).Error; err != nil {
			return nil, err
		}
		points := make([]*ops.WidgetDataPoint, 0, len(buckets))
		if widget.Kind == ops.WidgetKind_WIDGET_KIND_NUMBER {
			var total int64
			currency := ""
			for _, bucket := range buckets {
				total += bucket.Value
				if currency == "" {
					currency = bucket.Currency
				}
			}
			if len(buckets) > 0 {
				points = append(points, &ops.WidgetDataPoint{
					BucketStart: timestamppb.New(time.Unix(fromUnix, 0).UTC()),
					Currency:    currency, Value: total,
				})
			}
		} else {
			for _, bucket := range buckets {
				if int64(len(points)) >= int64(maxPoints) {
					break
				}
				points = append(points, &ops.WidgetDataPoint{
					BucketStart: timestamppb.New(bucket.BucketStart),
					Currency:    bucket.Currency, Value: bucket.Value,
				})
			}
		}
		out.Results = append(out.Results, &ops.WidgetQueryResult{
			WidgetId: widget.WidgetId, WidgetCode: widget.WidgetCode, MetricCode: widget.MetricCode,
			Grain: widget.Grain, DimensionCode: widget.DimensionCode, Points: points, Truncated: truncated,
		})
	}
	return out, nil
}
