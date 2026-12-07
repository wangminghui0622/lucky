package logic

import (
	"context"
	"encoding/json"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"gorm.io/gorm"
)

type dashboardRow struct {
	ID            uint64     `gorm:"column:id"`
	TenantID      uint64     `gorm:"column:tenant_id"`
	DashboardCode string     `gorm:"column:dashboard_code"`
	Title         string     `gorm:"column:title"`
	Status        uint32     `gorm:"column:status"`
	Version       uint64     `gorm:"column:version"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	UpdatedAt     time.Time  `gorm:"column:updated_at"`
	PublishedAt   *time.Time `gorm:"column:published_at"`
}

type dashboardWidgetRow struct {
	ID             uint64    `gorm:"column:id"`
	DashboardID    uint64    `gorm:"column:dashboard_id"`
	WidgetCode     string    `gorm:"column:widget_code"`
	Title          string    `gorm:"column:title"`
	Kind           uint32    `gorm:"column:kind"`
	MetricCode     string    `gorm:"column:metric_code"`
	Grain          uint32    `gorm:"column:grain"`
	DimensionCode  string    `gorm:"column:dimension_code"`
	GridX          uint32    `gorm:"column:grid_x"`
	GridY          uint32    `gorm:"column:grid_y"`
	GridWidth      uint32    `gorm:"column:grid_width"`
	GridHeight     uint32    `gorm:"column:grid_height"`
	DisplayOptions []byte    `gorm:"column:display_options"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func toDashboard(row *dashboardRow, widgets []dashboardWidgetRow) *ops.Dashboard {
	out := &ops.Dashboard{
		DashboardId: row.ID, DashboardCode: row.DashboardCode, Title: row.Title,
		Status: ops.DashboardStatus(row.Status), Version: row.Version, TenantId: row.TenantID,
		Widgets: make([]*ops.DashboardWidget, 0, len(widgets)),
	}
	for _, widget := range widgets {
		display := string(widget.DisplayOptions)
		if len(display) == 0 {
			display = "{}"
		}
		out.Widgets = append(out.Widgets, &ops.DashboardWidget{
			WidgetId: widget.ID, WidgetCode: widget.WidgetCode, Title: widget.Title,
			Kind: ops.WidgetKind(widget.Kind), MetricCode: widget.MetricCode, Grain: ops.TimeGrain(widget.Grain),
			DimensionCode: widget.DimensionCode, GridX: widget.GridX, GridY: widget.GridY,
			GridWidth: widget.GridWidth, GridHeight: widget.GridHeight, DisplayOptionsJson: display,
		})
	}
	return out
}

func loadDashboard(ctx context.Context, svcCtx *svc.ServiceContext, tenant, id uint64) (*ops.Dashboard, error) {
	var row dashboardRow
	if err := svcCtx.DB.WithContext(ctx).Table("reporting_dashboard").
		Select("id, tenant_id, dashboard_code, title, status, version, created_at, updated_at, published_at").
		Where("tenant_id = ? AND id = ?", tenant, id).
		Limit(1).
		Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	var widgets []dashboardWidgetRow
	if err := svcCtx.DB.WithContext(ctx).Table("reporting_dashboard_widget").
		Select(`id, dashboard_id, widget_code, title, kind, metric_code, grain, dimension_code,
			grid_x, grid_y, grid_width, grid_height, display_options, created_at, updated_at`).
		Where("tenant_id = ? AND dashboard_id = ?", tenant, id).
		Order("grid_y, grid_x, id").
		Scan(&widgets).Error; err != nil {
		return nil, err
	}
	return toDashboard(&row, widgets), nil
}

func dashboardGrainSupported(value string, grain ops.TimeGrain) bool {
	want := ""
	switch grain {
	case ops.TimeGrain_TIME_GRAIN_HOUR:
		want = "hour"
	case ops.TimeGrain_TIME_GRAIN_DAY:
		want = "day"
	case ops.TimeGrain_TIME_GRAIN_MONTH:
		want = "month"
	default:
		return false
	}
	for _, part := range splitComma(value) {
		if part == want {
			return true
		}
	}
	return false
}

func splitComma(value string) []string {
	out := make([]string, 0, 3)
	start := 0
	for i := 0; i <= len(value); i++ {
		if i == len(value) || value[i] == ',' {
			if i > start {
				out = append(out, value[start:i])
			}
			start = i + 1
		}
	}
	return out
}

func dashboardGrainSeconds(grain ops.TimeGrain) int64 {
	switch grain {
	case ops.TimeGrain_TIME_GRAIN_HOUR:
		return 3600
	case ops.TimeGrain_TIME_GRAIN_DAY:
		return 86400
	case ops.TimeGrain_TIME_GRAIN_MONTH:
		return 30 * 86400
	default:
		return 0
	}
}

func normalizeDisplayOptions(value string) string {
	if value == "" || !json.Valid([]byte(value)) {
		return "{}"
	}
	return value
}
