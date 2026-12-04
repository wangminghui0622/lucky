package logic

import (
	"bytes"
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ApproveTaskPlanPublicationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApproveTaskPlanPublicationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApproveTaskPlanPublicationLogic {
	return &ApproveTaskPlanPublicationLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ApproveTaskPlanPublicationLogic) ApproveTaskPlanPublication(in *ops.ApproveTaskPlanPublicationRequest) (*ops.TaskPlanPublicationApproval, error) {
	tenant := authzTenant(l.ctx)
	row, err := loadTaskPlanRow(l.ctx, l.svcCtx, tenant, in.Version)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, status.Error(codes.NotFound, "task plan not found")
	}
	if len(in.ExpectedConfigHash) > 0 && !bytes.Equal(row.ConfigHash, in.ExpectedConfigHash) {
		return nil, status.Error(codes.Aborted, "config hash conflict")
	}
	approver := in.ApproverId
	if approver == 0 {
		approver = 1
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE task_plan_publication_approval
		SET status=?, approver_id=?, approved_at=NOW(3)
		WHERE tenant_id=? AND plan_version=? AND status=?`,
		TaskPlanPublicationStatusApproved, approver, tenant, in.Version, TaskPlanPublicationStatusPending)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.FailedPrecondition, "publication request not pending")
	}
	return loadTaskPlanApproval(l.ctx, l.svcCtx, tenant, in.Version)
}
