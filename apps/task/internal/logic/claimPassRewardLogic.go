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

type ClaimPassRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimPassRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimPassRewardLogic {
	return &ClaimPassRewardLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ClaimPassRewardLogic) ClaimPassReward(in *task.ClaimPassRewardReq) (*task.ClaimPassRewardResp, error) {
	tenant := taskTenant(l.ctx)
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "userId required")
	}
	payload, err := loadPublishedTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}
	pass := findPass(payload, uint64(in.PassId))
	if pass == nil {
		return nil, status.Error(codes.NotFound, "pass not found")
	}
	var reward *taskPlanPassReward
	for _, item := range pass.Rewards {
		if item.Level == in.Level && item.Track == int32(in.Track) {
			reward = item
			break
		}
	}
	if reward == nil {
		return nil, status.Error(codes.NotFound, "pass reward not found")
	}
	requestID := in.RequestId
	if requestID == "" {
		requestID = uuid.NewString()
	}
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var existing struct {
			RewardTemplateID string `gorm:"column:reward_template_id"`
			RewardCount      uint32 `gorm:"column:reward_count"`
		}
		if err := tx.Table("task_pass_claim").
			Select("reward_template_id, reward_count").
			Where("tenant_id = ? AND user_id = ? AND pass_id = ? AND level = ? AND track = ?",
				tenant, in.UserId, in.PassId, in.Level, in.Track).
			Limit(1).
			Find(&existing).Error; err != nil {
			return err
		}
		if existing.RewardTemplateID != "" {
			reward.RewardTemplateID = existing.RewardTemplateID
			reward.RewardCount = existing.RewardCount
			return nil
		}
		var progress struct {
			XP      int64  `gorm:"column:xp"`
			Premium uint32 `gorm:"column:premium"`
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("task_pass_progress").
			Select("xp, premium").
			Where("tenant_id = ? AND user_id = ? AND pass_id = ?", tenant, in.UserId, in.PassId).
			Limit(1).
			Find(&progress).Error; err != nil {
			return err
		}
		level := uint32(0)
		if pass.XPPerLevel > 0 {
			level = uint32(progress.XP / pass.XPPerLevel)
			if level > pass.MaxLevel {
				level = pass.MaxLevel
			}
		}
		if level < reward.Level {
			return status.Error(codes.FailedPrecondition, "通行证等级不足")
		}
		if task.PassTrack(reward.Track) == task.PassTrack_PASS_TRACK_PREMIUM && progress.Premium != taskPassPremiumUnlocked {
			return status.Error(codes.FailedPrecondition, "高级通行证未解锁")
		}
		if err := grantTaskReward(l.ctx, l.svcCtx, tenant, uint64(in.UserId), reward.RewardTemplateID, reward.RewardCount, requestID); err != nil {
			return err
		}
		return tx.Table("task_pass_claim").Create(map[string]any{
			"request_id": requestID, "user_id": in.UserId, "pass_id": in.PassId,
			"level": in.Level, "track": in.Track,
			"reward_template_id": reward.RewardTemplateID, "reward_count": reward.RewardCount,
			"created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
		}).Error
	})
	if err != nil {
		if status.Code(err) == codes.Unknown {
			return nil, status.Error(codes.Aborted, "奖励已领取")
		}
		return nil, err
	}
	return &task.ClaimPassRewardResp{
		Level: in.Level, Track: in.Track,
		RewardTemplateId: reward.RewardTemplateID, RewardCount: reward.RewardCount,
	}, nil
}
