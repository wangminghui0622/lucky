package logic

import (
	"context"
	"fmt"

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
		if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT m.supported_grains
			FROM reporting_metric_definition m
			JOIN reporting_metric_dimension d ON d.tenant_id=m.tenant_id AND d.metric_code=m.metric_code
			WHERE m.tenant_id=? AND m.metric_code=? AND d.dimension_code=? AND m.status=? LIMIT 1`,
			tenant, widget.MetricCode, widget.DimensionCode, ReportingMetricStatusEnabled).Scan(&capability).Error; err != nil {
			return nil, err
		}
		if capability.SupportedGrains == "" || !dashboardGrainSupported(capability.SupportedGrains, widget.Grain) {
			return nil, status.Errorf(codes.InvalidArgument, "metric %s does not support grain %s", widget.MetricCode, widget.Grain)
		}
	}
	var dashboardID uint64
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if in.DashboardId == 0 {
			res := tx.Exec(`INSERT INTO reporting_dashboard
				(tenant_id, dashboard_code, title, status, version, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, NOW(3), NOW(3))`,
				tenant, in.DashboardCode, in.Title, DashboardStatusDraft, DashboardInitialVersion)
			if res.Error != nil {
				return res.Error
			}
			var inserted struct {
				ID uint64 `gorm:"column:id"`
			}
			if err := tx.Raw(`SELECT LAST_INSERT_ID() AS id`).Scan(&inserted).Error; err != nil {
				return err
			}
			dashboardID = inserted.ID
		} else {
			dashboardID = in.DashboardId
			res := tx.Exec(`UPDATE reporting_dashboard SET dashboard_code=?, title=?, version=version+1, updated_at=NOW(3)
				WHERE tenant_id=? AND id=? AND version=? AND status=?`,
				in.DashboardCode, in.Title, tenant, in.DashboardId, in.ExpectedVersion, DashboardStatusDraft)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return status.Error(codes.Aborted, "dashboard version conflict")
			}
		}
		if err := tx.Exec(`DELETE FROM reporting_dashboard_widget WHERE tenant_id=? AND dashboard_id=?`,
			tenant, dashboardID).Error; err != nil {
			return err
		}
		for _, widget := range in.Widgets {
			display := normalizeDisplayOptions(widget.DisplayOptionsJson)
			if err := tx.Exec(`INSERT INTO reporting_dashboard_widget
				(dashboard_id, widget_code, title, kind, metric_code, grain, dimension_code,
				 grid_x, grid_y, grid_width, grid_height, display_options, created_at, updated_at, tenant_id)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(3), NOW(3), ?)`,
				dashboardID, widget.WidgetCode, widget.Title, uint32(widget.Kind), widget.MetricCode,
				uint32(widget.Grain), widget.DimensionCode, widget.GridX, widget.GridY,
				widget.GridWidth, widget.GridHeight, display, tenant).Error; err != nil {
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
