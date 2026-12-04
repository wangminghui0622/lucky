package logic

import (
	"context"
	"errors"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type RetryExportTaskLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRetryExportTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetryExportTaskLogic {
	return &RetryExportTaskLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RetryExportTaskLogic) RetryExportTask(in *ops.RetryExportTaskRequest) (*ops.ExportTask, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE export_task
		SET status=?, progress=100, failure_reason='', updated_at=NOW()
		WHERE tenant_id=? AND id=?`, ExportTaskStatusSuccess, tenant, in.Id)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "export task not found")
	}
	task, err := loadExportTask(l.ctx, l.svcCtx, tenant, in.Id)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.NotFound, "export task not found")
	}
	return task, err
}
