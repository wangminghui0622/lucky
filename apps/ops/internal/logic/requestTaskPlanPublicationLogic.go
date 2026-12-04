package logic

import (
	"bytes"
	"context"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RequestTaskPlanPublicationLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRequestTaskPlanPublicationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RequestTaskPlanPublicationLogic {
	return &RequestTaskPlanPublicationLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RequestTaskPlanPublicationLogic) RequestTaskPlanPublication(in *ops.RequestTaskPlanPublicationRequest) (*ops.TaskPlanPublicationApproval, error) {
	tenant := authzTenant(l.ctx)
	row, err := loadTaskPlanRow(l.ctx, l.svcCtx, tenant, in.Version)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, status.Error(codes.NotFound, "task plan not found")
	}
	if row.Status != TaskPlanVersionStatusDraft {
		return nil, status.Error(codes.FailedPrecondition, "only draft can request publication")
	}
	if len(in.ExpectedConfigHash) > 0 && !bytes.Equal(row.ConfigHash, in.ExpectedConfigHash) {
		return nil, status.Error(codes.Aborted, "config hash conflict")
	}
	requester := in.RequesterId
	if requester == 0 {
		requester = 1
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO task_plan_publication_approval
		(plan_version, config_hash, requester_id, approver_id, status, requested_at, approved_at, tenant_id)
		VALUES (?, ?, ?, 0, ?, NOW(3), NULL, ?)
		ON DUPLICATE KEY UPDATE config_hash=VALUES(config_hash), requester_id=VALUES(requester_id),
		approver_id=0, status=?, requested_at=NOW(3), approved_at=NULL`,
		in.Version, row.ConfigHash, requester, TaskPlanPublicationStatusPending, tenant,
		TaskPlanPublicationStatusPending).Error; err != nil {
		return nil, err
	}
	return loadTaskPlanApproval(l.ctx, l.svcCtx, tenant, in.Version)
}

func loadTaskPlanApproval(ctx context.Context, svcCtx *svc.ServiceContext, tenant, version uint64) (*ops.TaskPlanPublicationApproval, error) {
	var row struct {
		Version     uint64     `gorm:"column:plan_version"`
		ConfigHash  []byte     `gorm:"column:config_hash"`
		RequesterID uint64     `gorm:"column:requester_id"`
		ApproverID  uint64     `gorm:"column:approver_id"`
		Status      uint32     `gorm:"column:status"`
		RequestedAt time.Time  `gorm:"column:requested_at"`
		ApprovedAt  *time.Time `gorm:"column:approved_at"`
	}
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT plan_version, config_hash, requester_id, approver_id, status, requested_at, approved_at
		FROM task_plan_publication_approval WHERE tenant_id=? AND plan_version=?`, tenant, version).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.Version == 0 {
		return nil, status.Error(codes.NotFound, "publication approval not found")
	}
	out := &ops.TaskPlanPublicationApproval{
		Version: row.Version, ConfigHash: row.ConfigHash, RequesterId: row.RequesterID,
		ApproverId: row.ApproverID, Approved: row.Status == TaskPlanPublicationStatusApproved,
		RequestedAtUnixMillis: row.RequestedAt.UnixMilli(),
	}
	if row.ApprovedAt != nil {
		out.ApprovedAtUnixMillis = row.ApprovedAt.UnixMilli()
	}
	return out, nil
}
