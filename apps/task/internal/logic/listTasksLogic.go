package logic

import (
	"context"
	"fmt"
	"time"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListTasksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTasksLogic {
	return &ListTasksLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListTasksLogic) ListTasks(in *task.ListTasksReq) (*task.ListTasksResp, error) {
	tenant := taskTenant(l.ctx)
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "userId required")
	}
	payload, err := loadPublishedTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}
	now := time.Now().In(taskCST)
	out := &task.ListTasksResp{
		Tasks:  make([]*task.TaskView, 0, len(payload.Tasks)),
		Passes: make([]*task.PassView, 0, len(payload.Passes)),
		Member: &task.MemberView{Tiers: make([]*task.MemberTierView, 0, len(payload.MemberTiers))},
	}
	var progressRows []struct {
		TaskID    uint64 `gorm:"column:task_id"`
		PeriodKey string `gorm:"column:period_key"`
		Amount    int64  `gorm:"column:amount"`
		Claimed   uint32 `gorm:"column:claimed_count"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("task_progress").
		Select("task_id, period_key, amount, claimed_count").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Scan(&progressRows).Error; err != nil {
		return nil, err
	}
	progress := make(map[string]struct {
		Amount  int64
		Claimed uint32
	})
	for _, row := range progressRows {
		progress[taskProgressKey(row.TaskID, row.PeriodKey)] = struct {
			Amount  int64
			Claimed uint32
		}{Amount: row.Amount, Claimed: row.Claimed}
	}
	for _, item := range payload.Tasks {
		if in.Period != 0 && item.Period != int32(in.Period) {
			continue
		}
		key := taskProgressKey(item.TaskID, taskPeriodKey(task.TaskPeriod(item.Period), now))
		value := progress[key]
		amount := value.Amount
		if task.TaskMetric(item.Metric) == task.TaskMetric_TASK_METRIC_SIGN_IN {
			var streak struct {
				Streak uint32 `gorm:"column:streak"`
			}
			_ = l.svcCtx.DB.WithContext(l.ctx).Table("task_sign_in").
				Select("streak").
				Where("tenant_id = ? AND user_id = ? AND task_id = ?", tenant, in.UserId, item.TaskID).
				Limit(1).
				Scan(&streak).Error
			if streak.Streak > 0 {
				amount = int64(streak.Streak)
			}
		}
		out.Tasks = append(out.Tasks, &task.TaskView{
			Definition: &task.TaskDefinition{
				TaskId: item.TaskID, Version: item.Version, Name: item.Name,
				Period: task.TaskPeriod(item.Period), Metric: task.TaskMetric(item.Metric),
				Target: item.Target, CycleLimit: item.CycleLimit,
				RewardTemplateId: item.RewardTemplateID, RewardCount: item.RewardCount,
			},
			Progress: amount, Claimed: value.Claimed,
			State: taskState(amount, value.Claimed, item.Target, item.CycleLimit),
		})
	}
	for _, pass := range payload.Passes {
		var row struct {
			XP      int64  `gorm:"column:xp"`
			Premium uint32 `gorm:"column:premium"`
		}
		_ = l.svcCtx.DB.WithContext(l.ctx).Table("task_pass_progress").
			Select("xp, premium").
			Where("tenant_id = ? AND user_id = ? AND pass_id = ?", tenant, in.UserId, pass.PassID).
			Limit(1).
			Scan(&row).Error
		level := uint32(0)
		if pass.XPPerLevel > 0 {
			level = uint32(row.XP / pass.XPPerLevel)
			if level > pass.MaxLevel {
				level = pass.MaxLevel
			}
		}
		item := &task.PassView{
			PassId: int64(pass.PassID), Version: int64(pass.Version), Name: pass.Name,
			XpPerLevel: pass.XPPerLevel, MaxLevel: pass.MaxLevel,
			XpPerSpendMinor: pass.XPPerSpendMinor, PremiumLine: task.PassPremiumLine(pass.PremiumLine),
			PremiumMemberLevel: pass.PremiumMemberLevel, Xp: row.XP, Level: level, Premium: row.Premium == taskPassPremiumUnlocked,
			Rewards: make([]*task.PassRewardView, 0, len(pass.Rewards)),
		}
		for _, reward := range pass.Rewards {
			item.Rewards = append(item.Rewards, &task.PassRewardView{
				Level: reward.Level, Track: task.PassTrack(reward.Track),
				RewardTemplateId: reward.RewardTemplateID, RewardCount: reward.RewardCount,
			})
		}
		out.Passes = append(out.Passes, item)
	}
	var member struct {
		Spend int64  `gorm:"column:spend_minor"`
		Level uint32 `gorm:"column:level"`
	}
	_ = l.svcCtx.DB.WithContext(l.ctx).Table("task_member").
		Select("spend_minor, level").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Limit(1).
		Scan(&member).Error
	out.Member.SpendMinor = member.Spend
	out.Member.Level = member.Level
	for _, tier := range payload.MemberTiers {
		out.Member.Tiers = append(out.Member.Tiers, &task.MemberTierView{
			Level: tier.Level, SpendMinor: tier.SpendMinor,
			RewardTemplateId: tier.RewardTemplateID, RewardCount: tier.RewardCount,
		})
	}
	return out, nil
}

func taskProgressKey(taskID uint64, periodKey string) string {
	return fmt.Sprintf("%d:%s", taskID, periodKey)
}
