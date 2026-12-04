package logic

import (
	"context"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CreateTaskPlanDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateTaskPlanDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTaskPlanDraftLogic {
	return &CreateTaskPlanDraftLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateTaskPlanDraftLogic) CreateTaskPlanDraft(in *ops.CreateTaskPlanDraftRequest) (*ops.TaskPlan, error) {
	tenant := authzTenant(l.ctx)
	blob, hash := encodeTaskPlanPayload(in.Tasks, in.Passes, in.MemberTiers)
	var row taskPlanRow
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT IGNORE INTO task_plan_head
			(singleton_id, current_version, latest_version, updated_at, tenant_id)
			VALUES (1, 0, 0, NOW(3), ?)`, tenant).Error; err != nil {
			return err
		}
		var head struct {
			LatestVersion uint64 `gorm:"column:latest_version"`
		}
		if err := tx.Raw(`SELECT latest_version FROM task_plan_head WHERE singleton_id=1 FOR UPDATE`).Scan(&head).Error; err != nil {
			return err
		}
		if head.LatestVersion != in.ExpectedLatestVersion {
			return status.Error(codes.Aborted, "task plan version conflict")
		}
		row = taskPlanRow{
			Version: head.LatestVersion + 1, Status: TaskPlanVersionStatusDraft, ConfigHash: hash, ConfigBlob: blob,
			CreatedAt: time.Now(),
		}
		if err := tx.Exec(`INSERT INTO task_plan_version
			(version, status, config_hash, config_blob, created_at, tenant_id)
			VALUES (?, ?, ?, ?, NOW(3), ?)`,
			row.Version, TaskPlanVersionStatusDraft, row.ConfigHash, row.ConfigBlob, tenant).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE task_plan_head SET latest_version=?, updated_at=NOW(3) WHERE singleton_id=1`, row.Version).Error
	})
	if err != nil {
		return nil, err
	}
	return row.toProto(row.payload()), nil
}
