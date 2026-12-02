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
		if err := tx.Raw(`SELECT reward_template_id, reward_count FROM task_member_claim
			WHERE tenant_id=? AND user_id=? AND level=?`, tenant, in.UserId, in.Level).Scan(&existing).Error; err != nil {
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
		if err := tx.Raw(`SELECT spend_minor FROM task_member
			WHERE tenant_id=? AND user_id=? FOR UPDATE`, tenant, in.UserId).Scan(&member).Error; err != nil {
			return err
		}
		if member.SpendMinor < tier.SpendMinor {
			return status.Error(codes.FailedPrecondition, "会员累计消费不足")
		}
		if err := grantTaskReward(l.ctx, l.svcCtx, tenant, uint64(in.UserId), tier.RewardTemplateID, tier.RewardCount, requestID); err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO task_member_claim
			(request_id, user_id, level, reward_template_id, reward_count, created_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, NOW(), ?)`,
			requestID, in.UserId, in.Level, tier.RewardTemplateID, tier.RewardCount, tenant).Error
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
