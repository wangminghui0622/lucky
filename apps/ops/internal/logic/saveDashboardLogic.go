package logic

import (
	"context"
	"fmt"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type SaveDashboardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDashboardLogic {
	return &SaveDashboardLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *SaveDashboardLogic) SaveDashboard(in *ops.SaveDashboardRequest) (*ops.Dashboard, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	if in.DashboardCode == "" || in.Title == "" {
		return nil, status.Error(codes.InvalidArgument, "dashboardCode/title required")
	}
	if len(in.Widgets) == 0 || len(in.Widgets) > 100 {
		return nil, status.Error(codes.InvalidArgument, "widgets must be 1..100")
	}
	seen := make(map[string]struct{}, len(in.Widgets))
	for _, widget := range in.Widgets {
		if widget.WidgetCode == "" || widget.MetricCode == "" || widget.DimensionCode == "" {
			return nil, status.Error(codes.InvalidArgument, "widget code/metric/dimension required")
		}
		if _, ok := seen[widget.WidgetCode]; ok {
			return nil, status.Error(codes.InvalidArgument, "duplicate widget code")
		}
		seen[widget.WidgetCode] = struct{}{}
		var capability struct {
			SupportedGrains string `gorm:"column:supported_grains"`
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("reporting_metric_definition AS m").
			Select("m.supported_grains").
			Joins("JOIN reporting_metric_dimension d ON d.tenant_id = m.tenant_id AND d.metric_code = m.metric_code").
			Where("m.tenant_id = ? AND m.metric_code = ? AND d.dimension_code = ? AND m.status = ?",
				tenant, widget.MetricCode, widget.DimensionCode, ReportingMetricStatusEnabled).
			Limit(1).
			Scan(&capability).Error; err != nil {
			return nil, err
		}
		if capability.SupportedGrains == "" || !dashboardGrainSupported(capability.SupportedGrains, widget.Grain) {
			return nil, status.Errorf(codes.InvalidArgument, "metric %s does not support grain %s", widget.MetricCode, widget.Grain)
		}
	}
	var dashboardID uint64
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if in.DashboardId == 0 {
			dashboard := struct {
				ID            uint64    `gorm:"column:id;primaryKey"`
				TenantID      uint64    `gorm:"column:tenant_id"`
				DashboardCode string    `gorm:"column:dashboard_code"`
				Title         string    `gorm:"column:title"`
				Status        uint32    `gorm:"column:status"`
				Version       uint64    `gorm:"column:version"`
				CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
				UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime"`
			}{
				TenantID: tenant, DashboardCode: in.DashboardCode, Title: in.Title,
				Status: DashboardStatusDraft, Version: DashboardInitialVersion,
			}
			if err := tx.Table("reporting_dashboard").Create(&dashboard).Error; err != nil {
				return err
			}
			dashboardID = dashboard.ID
		} else {
			dashboardID = in.DashboardId
			res := tx.Table("reporting_dashboard").
				Where("tenant_id = ? AND id = ? AND version = ? AND status = ?",
					tenant, in.DashboardId, in.ExpectedVersion, DashboardStatusDraft).
				Updates(map[string]any{
					"dashboard_code": in.DashboardCode, "title": in.Title,
					"version": gorm.Expr("version + 1"), "updated_at": gorm.Expr("NOW(3)"),
				})
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return status.Error(codes.Aborted, "dashboard version conflict")
			}
		}
		if err := tx.Table("reporting_dashboard_widget").
			Where("tenant_id = ? AND dashboard_id = ?", tenant, dashboardID).
			Delete(map[string]any{}).Error; err != nil {
			return err
		}
		for _, widget := range in.Widgets {
			display := normalizeDisplayOptions(widget.DisplayOptionsJson)
			if err := tx.Table("reporting_dashboard_widget").Create(map[string]any{
				"dashboard_id": dashboardID, "widget_code": widget.WidgetCode,
				"title": widget.Title, "kind": uint32(widget.Kind), "metric_code": widget.MetricCode,
				"grain": uint32(widget.Grain), "dimension_code": widget.DimensionCode,
				"grid_x": widget.GridX, "grid_y": widget.GridY,
				"grid_width": widget.GridWidth, "grid_height": widget.GridHeight,
				"display_options": display, "created_at": gorm.Expr("NOW(3)"),
				"updated_at": gorm.Expr("NOW(3)"), "tenant_id": tenant,
			}).Error; err != nil {
				return fmt.Errorf("insert widget %s: %w", widget.WidgetCode, err)
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return loadDashboard(l.ctx, l.svcCtx, tenant, dashboardID)
}
