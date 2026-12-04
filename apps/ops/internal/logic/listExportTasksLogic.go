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
	where := "tenant_id=?"
	args := []any{tenant}
	if in.TaskType != "" {
		where += " AND task_type=?"
		args = append(args, in.TaskType)
	}
	if in.Status != StatusUnspecified {
		where += " AND status=?"
		args = append(args, uint32(in.Status))
	}
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count FROM export_task WHERE `+where, args...).
		Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []exportTaskRow
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, tenant_id, task_type, task_name, status, progress,
		filename, params, file_size, failure_reason, created_at, updated_at
		FROM export_task WHERE `+where+` ORDER BY id DESC LIMIT ? OFFSET ?`, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListExportTasksReply{Items: make([]*ops.ExportTask, 0, len(rows)), Total: uint64(total.Count)}
	for i := range rows {
		out.Items = append(out.Items, rows[i].toProto())
	}
	return out, nil
}
