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
	"gorm.io/gorm/clause"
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
		if err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("task_sign_in").
			Select("last_date, streak").
			Where("tenant_id = ? AND user_id = ? AND task_id = ?", tenant, in.UserId, in.TaskId).
			Limit(1).
			Find(&row).Error; err != nil {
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
		if err := tx.Table("task_sign_in").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
				"last_date": today, "streak": streak, "updated_at": gorm.Expr("NOW()"),
			})}).
			Create(map[string]any{
				"user_id": in.UserId, "task_id": in.TaskId, "last_date": today, "streak": streak,
				"updated_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error; err != nil {
			return err
		}
		periodKey := taskPeriodKey(task.TaskPeriod(definition.Period), now)
		return tx.Table("task_progress").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
				"amount": streak, "updated_at": gorm.Expr("NOW()"),
			})}).
			Create(map[string]any{
				"user_id": in.UserId, "task_id": in.TaskId, "period_key": periodKey,
				"amount": streak, "claimed_count": 0, "updated_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error
	})
	if err != nil {
		return nil, err
	}
	return &task.SignInTaskResp{Streak: streak, CalendarDate: today, AlreadySigned: already}, nil
}
