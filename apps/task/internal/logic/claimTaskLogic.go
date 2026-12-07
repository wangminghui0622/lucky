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
	"gorm.io/gorm/clause"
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
		if err := tx.Table("task_claim").
			Select("reward_template_id, reward_count, claimed_count").
			Where("request_id = ? AND tenant_id = ?", requestID, tenant).
			Limit(1).
			Find(&existing).Error; err != nil {
			return err
		}
		if existing.RewardTemplateID != "" {
			resp.RewardTemplateId = existing.RewardTemplateID
			resp.RewardCount = existing.RewardCount
			resp.Claimed = existing.ClaimedCount
			return nil
		}
		if err := tx.Table("task_progress").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"user_id": gorm.Expr("user_id")})}).
			Create(map[string]any{
				"user_id": in.UserId, "task_id": in.TaskId, "period_key": periodKey,
				"amount": 0, "claimed_count": 0, "updated_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error; err != nil {
			return err
		}
		var progress struct {
			Amount  int64  `gorm:"column:amount"`
			Claimed uint32 `gorm:"column:claimed_count"`
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("task_progress").
			Select("amount, claimed_count").
			Where("tenant_id = ? AND user_id = ? AND task_id = ? AND period_key = ?",
				tenant, in.UserId, in.TaskId, periodKey).
			Limit(1).
			Find(&progress).Error; err != nil {
			return err
		}
		if progress.Amount < definition.Target {
			return status.Error(codes.FailedPrecondition, "任务未完成")
		}
		if definition.CycleLimit > 0 && progress.Claimed >= definition.CycleLimit {
			return status.Error(codes.FailedPrecondition, "奖励已领取")
		}
		claimed := progress.Claimed + 1
		if err := tx.Table("task_progress").
			Where("tenant_id = ? AND user_id = ? AND task_id = ? AND period_key = ?",
				tenant, in.UserId, in.TaskId, periodKey).
			Updates(map[string]any{"claimed_count": claimed, "updated_at": gorm.Expr("NOW()")}).Error; err != nil {
			return err
		}
		if err := grantTaskReward(l.ctx, l.svcCtx, tenant, uint64(in.UserId), definition.RewardTemplateID, definition.RewardCount, requestID); err != nil {
			return err
		}
		if err := tx.Table("task_claim").Create(map[string]any{
			"request_id": requestID, "user_id": in.UserId, "task_id": in.TaskId,
			"reward_template_id": definition.RewardTemplateID, "reward_count": definition.RewardCount,
			"claimed_count": claimed, "created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
		}).Error; err != nil {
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
