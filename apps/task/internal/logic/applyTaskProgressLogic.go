package logic

import (
	"context"
	"math"
	"strings"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ApplyTaskProgressLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApplyTaskProgressLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyTaskProgressLogic {
	return &ApplyTaskProgressLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func taskMemberLevel(tiers []*taskPlanTier, spend int64) uint32 {
	var level uint32
	for _, tier := range tiers {
		if tier != nil && spend >= tier.SpendMinor && tier.Level > level {
			level = tier.Level
		}
	}
	return level
}

func (l *ApplyTaskProgressLogic) ApplyTaskProgress(in *task.ApplyTaskProgressReq) (*task.ApplyTaskProgressResp, error) {
	eventID := strings.TrimSpace(in.EventId)
	if in.UserId <= 0 || eventID == "" || len(eventID) > 64 || in.Amount <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id, event_id and positive amount are required")
	}
	if in.Metric == task.TaskMetric_TASK_METRIC_UNSPECIFIED || in.Metric == task.TaskMetric_TASK_METRIC_SIGN_IN {
		return nil, status.Error(codes.InvalidArgument, "metric cannot be applied externally")
	}
	tenant := taskTenant(l.ctx)
	payload, err := loadPublishedTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}
	now := nowCST()
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Exec(`INSERT IGNORE INTO task_event (event_id, created_at, tenant_id) VALUES (?, NOW(), ?)`,
			eventID, tenant)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			// Duplicate event: already applied, stay idempotent.
			return nil
		}
		for _, item := range payload.Tasks {
			if item == nil || item.Metric != int32(in.Metric) {
				continue
			}
			periodKey := taskPeriodKey(task.TaskPeriod(item.Period), now)
			if err := tx.Exec(`INSERT INTO task_progress
				(user_id, task_id, period_key, amount, claimed_count, updated_at, tenant_id)
				VALUES (?, ?, ?, ?, 0, NOW(), ?)
				ON DUPLICATE KEY UPDATE amount = LEAST(amount + VALUES(amount), ?), updated_at = NOW()`,
				in.UserId, item.TaskID, periodKey, in.Amount, tenant, int64(1<<62)).Error; err != nil {
				return err
			}
		}
		if in.Metric != task.TaskMetric_TASK_METRIC_DRAW_SPEND_MINOR {
			return nil
		}
		for _, pass := range payload.Passes {
			if pass == nil || pass.XPPerSpendMinor <= 0 || in.Amount > (1<<62)/pass.XPPerSpendMinor {
				continue
			}
			delta := in.Amount * pass.XPPerSpendMinor
			capXP := int64(1 << 62)
			if pass.XPPerLevel > 0 && pass.MaxLevel > 0 {
				if pass.XPPerLevel <= (1<<62)/int64(pass.MaxLevel) {
					capXP = pass.XPPerLevel * int64(pass.MaxLevel)
				}
			}
			if err := tx.Exec(`INSERT INTO task_pass_progress
				(user_id, pass_id, xp, premium, updated_at, tenant_id)
				VALUES (?, ?, ?, 0, NOW(), ?)
				ON DUPLICATE KEY UPDATE xp = LEAST(xp + VALUES(xp), ?), updated_at = NOW()`,
				in.UserId, pass.PassID, delta, tenant, capXP).Error; err != nil {
				return err
			}
		}
		if len(payload.MemberTiers) > 0 {
			if err := tx.Exec(`INSERT INTO task_member
				(user_id, spend_minor, level, updated_at, tenant_id)
				VALUES (?, ?, 0, NOW(), ?)
				ON DUPLICATE KEY UPDATE spend_minor = LEAST(spend_minor + VALUES(spend_minor), ?), updated_at = NOW()`,
				in.UserId, in.Amount, tenant, int64(1<<62)).Error; err != nil {
				return err
			}
			var spend int64
			if err := tx.Table("task_member").Select("spend_minor").
				Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
				Limit(1).Scan(&spend).Error; err != nil {
				return err
			}
			level := taskMemberLevel(payload.MemberTiers, spend)
			if err := tx.Exec(`UPDATE task_member SET level = ?, updated_at = NOW()
				WHERE tenant_id = ? AND user_id = ?`, level, tenant, in.UserId).Error; err != nil {
				return err
			}
		}
		_ = math.MaxInt64
		return nil
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &task.ApplyTaskProgressResp{}, nil
}
