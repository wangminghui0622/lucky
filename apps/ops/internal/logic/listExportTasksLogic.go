package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListExportTasksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListExportTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListExportTasksLogic {
	return &ListExportTasksLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListExportTasksLogic) ListExportTasks(in *ops.ListExportTasksRequest) (*ops.ListExportTasksReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	query := l.svcCtx.DB.WithContext(l.ctx).Table("export_task").Where("tenant_id = ?", tenant)
	if in.TaskType != "" {
		query = query.Where("task_type = ?", in.TaskType)
	}
	if in.Status != StatusUnspecified {
		query = query.Where("status = ?", uint32(in.Status))
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []exportTaskRow
	if err := query.
		Select(`id, tenant_id, task_type, task_name, status, progress,
			filename, params, file_size, failure_reason, created_at, updated_at`).
		Order("id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListExportTasksReply{Items: make([]*ops.ExportTask, 0, len(rows)), Total: uint64(total)}
	for i := range rows {
		out.Items = append(out.Items, rows[i].toProto())
	}
	return out, nil
}
