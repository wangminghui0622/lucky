package reporting

import (
	"strconv"
	"strings"
	"time"

	"google.golang.org/protobuf/types/known/timestamppb"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
)

func toMetricDefinition(definition *ops.MetricDefinition) types.MetricDefinitionResp {
	out := types.MetricDefinitionResp{
		MetricCode: definition.MetricCode, Title: definition.Title,
		StandardMetric: definition.StandardMetric.String(), ValueKind: definition.ValueKind.String(),
		DimensionCodes:  definition.DimensionCodes,
		SupportedGrains: make([]string, 0, len(definition.SupportedGrains)),
	}
	for _, grain := range definition.SupportedGrains {
		out.SupportedGrains = append(out.SupportedGrains, grain.String())
	}
	return out
}

func toDashboard(dashboard *ops.Dashboard) types.DashboardResp {
	out := types.DashboardResp{
		DashboardCode: dashboard.DashboardCode, Title: dashboard.Title,
		Status: dashboard.Status.String(), Widgets: make([]types.DashboardWidgetResp, 0, len(dashboard.Widgets)),
	}
	if dashboard.DashboardId > 0 {
		out.DashboardId = strconv.FormatUint(dashboard.DashboardId, 10)
	}
	if dashboard.Version > 0 {
		out.Version = strconv.FormatUint(dashboard.Version, 10)
	}
	if dashboard.TenantId > 0 {
		out.TenantId = strconv.FormatUint(dashboard.TenantId, 10)
	}
	for _, widget := range dashboard.Widgets {
		item := types.DashboardWidgetResp{
			WidgetCode: widget.WidgetCode, Title: widget.Title, Kind: widget.Kind.String(),
			MetricCode: widget.MetricCode, Grain: widget.Grain.String(), DimensionCode: widget.DimensionCode,
			GridX: widget.GridX, GridY: widget.GridY, GridWidth: widget.GridWidth, GridHeight: widget.GridHeight,
			DisplayOptionsJson: widget.DisplayOptionsJson,
		}
		if widget.WidgetId > 0 {
			item.WidgetId = strconv.FormatUint(widget.WidgetId, 10)
		}
		out.Widgets = append(out.Widgets, item)
	}
	return out
}

func parseWidgetKind(value string) ops.WidgetKind {
	switch value {
	case "WIDGET_KIND_NUMBER", "1":
		return ops.WidgetKind_WIDGET_KIND_NUMBER
	case "WIDGET_KIND_LINE", "2":
		return ops.WidgetKind_WIDGET_KIND_LINE
	case "WIDGET_KIND_BAR", "3":
		return ops.WidgetKind_WIDGET_KIND_BAR
	case "WIDGET_KIND_TABLE", "4":
		return ops.WidgetKind_WIDGET_KIND_TABLE
	default:
		return ops.WidgetKind_WIDGET_KIND_UNSPECIFIED
	}
}

func parseTimeGrain(value string) ops.TimeGrain {
	switch value {
	case "TIME_GRAIN_HOUR", "1":
		return ops.TimeGrain_TIME_GRAIN_HOUR
	case "TIME_GRAIN_DAY", "2":
		return ops.TimeGrain_TIME_GRAIN_DAY
	case "TIME_GRAIN_MONTH", "3":
		return ops.TimeGrain_TIME_GRAIN_MONTH
	default:
		return ops.TimeGrain_TIME_GRAIN_UNSPECIFIED
	}
}

func parseDashboardWidgets(rows []types.DashboardWidgetReq) []*ops.DashboardWidget {
	out := make([]*ops.DashboardWidget, 0, len(rows))
	for _, row := range rows {
		widget := &ops.DashboardWidget{
			WidgetCode: row.WidgetCode, Title: row.Title, Kind: parseWidgetKind(row.Kind),
			MetricCode: row.MetricCode, Grain: parseTimeGrain(row.Grain), DimensionCode: row.DimensionCode,
			GridX: row.GridX, GridY: row.GridY, GridWidth: row.GridWidth, GridHeight: row.GridHeight,
			DisplayOptionsJson: row.DisplayOptionsJson,
		}
		if value, err := strconv.ParseUint(row.WidgetId, 10, 64); err == nil {
			widget.WidgetId = value
		}
		out = append(out, widget)
	}
	return out
}

func toWidgetQueryResult(result *ops.WidgetQueryResult) types.WidgetQueryResultResp {
	out := types.WidgetQueryResultResp{
		WidgetCode: result.WidgetCode, MetricCode: result.MetricCode, Grain: result.Grain.String(),
		DimensionCode: result.DimensionCode, Truncated: result.Truncated,
		Points: make([]types.WidgetDataPointResp, 0, len(result.Points)),
	}
	if result.WidgetId > 0 {
		out.WidgetId = strconv.FormatUint(result.WidgetId, 10)
	}
	for _, point := range result.Points {
		item := types.WidgetDataPointResp{Currency: point.Currency, Value: strconv.FormatInt(point.Value, 10)}
		if point.BucketStart != nil {
			item.BucketStart = point.BucketStart.AsTime().Format(time.RFC3339)
		}
		out.Points = append(out.Points, item)
	}
	return out
}

func parseTimestamp(value string) (*timestamppb.Timestamp, error) {
	if strings.TrimSpace(value) == "" {
		return nil, nil
	}
	parsed, err := time.Parse(time.RFC3339, value)
	if err != nil {
		return nil, err
	}
	return timestamppb.New(parsed), nil
}
