package logic

import (
	"context"
	"time"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type SignInTaskLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSignInTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SignInTaskLogic {
	return &SignInTaskLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *SignInTaskLogic) SignInTask(in *task.SignInTaskReq) (*task.SignInTaskResp, error) {
	tenant := taskTenant(l.ctx)
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "userId required")
	}
	payload, err := loadPublishedTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}
	definition := findTask(payload, uint64(in.TaskId), uint64(in.Version))
	if definition == nil || task.TaskMetric(definition.Metric) != task.TaskMetric_TASK_METRIC_SIGN_IN {
		return nil, status.Error(codes.NotFound, "sign-in task not found")
	}
	now := time.Now().In(taskCST)
	today := now.Format("2006-01-02")
	yesterday := now.AddDate(0, 0, -1).Format("2006-01-02")
	var streak uint32
	var already bool
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			LastDate string `gorm:"column:last_date"`
			Streak   uint32 `gorm:"column:streak"`
		}
		if err := tx.Raw(`SELECT last_date, streak FROM task_sign_in
			WHERE tenant_id=? AND user_id=? AND task_id=? FOR UPDATE`,
			tenant, in.UserId, in.TaskId).Scan(&row).Error; err != nil {
			return err
		}
		if row.LastDate == today {
			streak = row.Streak
			already = true
			return nil
		}
		if row.LastDate == yesterday {
			streak = row.Streak + 1
		} else {
			streak = 1
		}
		if err := tx.Exec(`INSERT INTO task_sign_in (user_id, task_id, last_date, streak, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, NOW(), ?)
			ON DUPLICATE KEY UPDATE last_date=VALUES(last_date), streak=VALUES(streak), updated_at=NOW()`,
			in.UserId, in.TaskId, today, streak, tenant).Error; err != nil {
			return err
		}
		periodKey := taskPeriodKey(task.TaskPeriod(definition.Period), now)
		return tx.Exec(`INSERT INTO task_progress
			(user_id, task_id, period_key, amount, claimed_count, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, 0, NOW(), ?)
			ON DUPLICATE KEY UPDATE amount=VALUES(amount), updated_at=NOW()`,
			in.UserId, in.TaskId, periodKey, streak, tenant).Error
	})
	if err != nil {
		return nil, err
	}
	return &task.SignInTaskResp{Streak: streak, CalendarDate: today, AlreadySigned: already}, nil
}
