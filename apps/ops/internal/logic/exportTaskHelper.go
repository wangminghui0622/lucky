package logic

import (
	"context"
	"time"

	"gorm.io/gorm"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
)

type exportTaskRow struct {
	ID            uint64    `gorm:"column:id"`
	TenantID      uint64    `gorm:"column:tenant_id"`
	TaskType      string    `gorm:"column:task_type"`
	TaskName      string    `gorm:"column:task_name"`
	Status        uint32    `gorm:"column:status"`
	Progress      uint32    `gorm:"column:progress"`
	Filename      string    `gorm:"column:filename"`
	Params        string    `gorm:"column:params"`
	FileSize      int64     `gorm:"column:file_size"`
	FailureReason string    `gorm:"column:failure_reason"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

func (r *exportTaskRow) toProto() *ops.ExportTask {
	return &ops.ExportTask{
		Id: r.ID, TenantId: r.TenantID, TaskType: r.TaskType, TaskName: r.TaskName,
		Status: ops.ExportTaskStatus(r.Status), Progress: r.Progress, Filename: r.Filename,
		Params: r.Params, FileSize: r.FileSize, FailureReason: r.FailureReason,
		CreatedAtUnixMillis: r.CreatedAt.UnixMilli(), UpdatedAtUnixMillis: r.UpdatedAt.UnixMilli(),
	}
}

func loadExportTask(ctx context.Context, svcCtx *svc.ServiceContext, tenant, id uint64) (*ops.ExportTask, error) {
	var row exportTaskRow
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT id, tenant_id, task_type, task_name, status, progress,
		filename, params, file_size, failure_reason, created_at, updated_at
		FROM export_task WHERE tenant_id=? AND id=?`, tenant, id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	return row.toProto(), nil
}
