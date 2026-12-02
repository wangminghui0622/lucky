package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ClaimTaskLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimTaskLogic {
	return &ClaimTaskLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ClaimTaskLogic) ClaimTask(in *task.ClaimTaskReq) (*task.ClaimTaskResp, error) {
	tenant := taskTenant(l.ctx)
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "userId required")
	}
	payload, err := loadPublishedTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}
	definition := findTask(payload, uint64(in.TaskId), uint64(in.Version))
	if definition == nil {
		return nil, status.Error(codes.NotFound, "task not found")
	}
	requestID := in.RequestId
	if requestID == "" {
		requestID = uuid.NewString()
	}
	periodKey := taskPeriodKey(task.TaskPeriod(definition.Period), nowCST())
	resp := &task.ClaimTaskResp{
		RewardTemplateId: definition.RewardTemplateID, RewardCount: definition.RewardCount,
	}
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var existing struct {
			RewardTemplateID string `gorm:"column:reward_template_id"`
			RewardCount      uint32 `gorm:"column:reward_count"`
			ClaimedCount     uint32 `gorm:"column:claimed_count"`
		}
		if err := tx.Raw(`SELECT reward_template_id, reward_count, claimed_count FROM task_claim
			WHERE request_id=? AND tenant_id=?`, requestID, tenant).Scan(&existing).Error; err != nil {
			return err
		}
		if existing.RewardTemplateID != "" {
			resp.RewardTemplateId = existing.RewardTemplateID
			resp.RewardCount = existing.RewardCount
			resp.Claimed = existing.ClaimedCount
			return nil
		}
		if err := tx.Exec(`INSERT IGNORE INTO task_progress
			(user_id, task_id, period_key, amount, claimed_count, updated_at, tenant_id)
			VALUES (?, ?, ?, 0, 0, NOW(), ?)`, in.UserId, in.TaskId, periodKey, tenant).Error; err != nil {
			return err
		}
		var progress struct {
			Amount  int64  `gorm:"column:amount"`
			Claimed uint32 `gorm:"column:claimed_count"`
		}
		if err := tx.Raw(`SELECT amount, claimed_count FROM task_progress
			WHERE tenant_id=? AND user_id=? AND task_id=? AND period_key=? FOR UPDATE`,
			tenant, in.UserId, in.TaskId, periodKey).Scan(&progress).Error; err != nil {
			return err
		}
		if progress.Amount < definition.Target {
			return status.Error(codes.FailedPrecondition, "任务未完成")
		}
		if definition.CycleLimit > 0 && progress.Claimed >= definition.CycleLimit {
			return status.Error(codes.FailedPrecondition, "奖励已领取")
		}
		claimed := progress.Claimed + 1
		if err := tx.Exec(`UPDATE task_progress SET claimed_count=?, updated_at=NOW()
			WHERE tenant_id=? AND user_id=? AND task_id=? AND period_key=?`,
			claimed, tenant, in.UserId, in.TaskId, periodKey).Error; err != nil {
			return err
		}
		if err := grantTaskReward(l.ctx, l.svcCtx, tenant, uint64(in.UserId), definition.RewardTemplateID, definition.RewardCount, requestID); err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO task_claim
			(request_id, user_id, task_id, reward_template_id, reward_count, claimed_count, created_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, NOW(), ?)`,
			requestID, in.UserId, in.TaskId, definition.RewardTemplateID, definition.RewardCount, claimed, tenant).Error; err != nil {
			return err
		}
		resp.Claimed = claimed
		return nil
	})
	if err != nil {
		return nil, err
	}
	return resp, nil
}
