package logic

import (
	"bytes"
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type PublishTaskPlanLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishTaskPlanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishTaskPlanLogic {
	return &PublishTaskPlanLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PublishTaskPlanLogic) PublishTaskPlan(in *ops.PublishTaskPlanRequest) (*ops.TaskPlan, error) {
	tenant := authzTenant(l.ctx)
	row, err := loadTaskPlanRow(l.ctx, l.svcCtx, tenant, in.Version)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, status.Error(codes.NotFound, "task plan not found")
	}
	if row.Status != TaskPlanVersionStatusDraft {
		return nil, status.Error(codes.FailedPrecondition, "only draft can be published")
	}
	if len(in.ExpectedConfigHash) > 0 && !bytes.Equal(row.ConfigHash, in.ExpectedConfigHash) {
		return nil, status.Error(codes.Aborted, "config hash conflict")
	}
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`UPDATE task_plan_version SET status=? WHERE tenant_id=? AND status=?`,
			TaskPlanVersionStatusRetired, tenant, TaskPlanVersionStatusPublished).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE task_plan_version SET status=?, published_at=NOW(3) WHERE tenant_id=? AND version=?`,
			TaskPlanVersionStatusPublished, tenant, in.Version).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE task_plan_head SET current_version=?, updated_at=NOW(3) WHERE singleton_id=1`, in.Version).Error
	})
	if err != nil {
		return nil, err
	}
	return NewGetTaskPlanLogic(l.ctx, l.svcCtx).GetTaskPlan(&ops.GetTaskPlanRequest{Version: in.Version})
}
