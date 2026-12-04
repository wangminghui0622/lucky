package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type PublishDashboardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishDashboardLogic {
	return &PublishDashboardLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PublishDashboardLogic) PublishDashboard(in *ops.PublishDashboardRequest) (*ops.Dashboard, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE reporting_dashboard
		SET status=?, version=version+1, published_at=NOW(3), updated_at=NOW(3)
		WHERE tenant_id=? AND id=? AND version=? AND status=?`,
		DashboardStatusPublished, tenant, in.DashboardId, in.ExpectedVersion, DashboardStatusDraft)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected != 1 {
		return nil, status.Error(codes.Aborted, "dashboard version conflict")
	}
	dashboard, err := loadDashboard(l.ctx, l.svcCtx, tenant, in.DashboardId)
	if err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, status.Error(codes.NotFound, "dashboard not found")
		}
		return nil, err
	}
	return dashboard, nil
}
