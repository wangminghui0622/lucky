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

type ClaimMemberRewardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimMemberRewardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimMemberRewardLogic {
	return &ClaimMemberRewardLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ClaimMemberRewardLogic) ClaimMemberReward(in *task.ClaimMemberRewardReq) (*task.ClaimMemberRewardResp, error) {
	tenant := taskTenant(l.ctx)
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "userId required")
	}
	payload, err := loadPublishedTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}
	tier := findTier(payload, in.Level)
	if tier == nil {
		return nil, status.Error(codes.NotFound, "member tier not found")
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
		if err := tx.Table("task_member_claim").
			Select("reward_template_id, reward_count").
			Where("tenant_id = ? AND user_id = ? AND level = ?", tenant, in.UserId, in.Level).
			Limit(1).
			Find(&existing).Error; err != nil {
			return err
		}
		if existing.RewardTemplateID != "" {
			tier.RewardTemplateID = existing.RewardTemplateID
			tier.RewardCount = existing.RewardCount
			return nil
		}
		var member struct {
			SpendMinor int64 `gorm:"column:spend_minor"`
		}
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("task_member").
			Select("spend_minor").
			Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
			Limit(1).
			Find(&member).Error; err != nil {
			return err
		}
		if member.SpendMinor < tier.SpendMinor {
			return status.Error(codes.FailedPrecondition, "会员累计消费不足")
		}
		if err := grantTaskReward(l.ctx, l.svcCtx, tenant, uint64(in.UserId), tier.RewardTemplateID, tier.RewardCount, requestID); err != nil {
			return err
		}
		return tx.Table("task_member_claim").Create(map[string]any{
			"request_id": requestID, "user_id": in.UserId, "level": in.Level,
			"reward_template_id": tier.RewardTemplateID, "reward_count": tier.RewardCount,
			"created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
		}).Error
	})
	if err != nil {
		if status.Code(err) == codes.Unknown {
			return nil, status.Error(codes.Aborted, "奖励已领取")
		}
		return nil, err
	}
	return &task.ClaimMemberRewardResp{
		RewardTemplateId: tier.RewardTemplateID, RewardCount: tier.RewardCount, Claimed: in.Level,
	}, nil
}
