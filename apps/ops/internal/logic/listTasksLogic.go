package logic

import (
	"context"
	"fmt"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTasksLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTasksLogic {
	return &ListTasksLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListTasksLogic) ListTasks(in *ops.ListTasksRequest) (*ops.ListTasksReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	var head struct {
		CurrentVersion uint64 `gorm:"column:current_version"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("task_plan_head").
		Select("current_version").
		Where("singleton_id = 1").
		Limit(1).
		Scan(&head).Error; err != nil {
		return nil, err
	}
	if head.CurrentVersion == 0 {
		return &ops.ListTasksReply{}, nil
	}
	row, err := loadTaskPlanRow(l.ctx, l.svcCtx, tenant, head.CurrentVersion)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return &ops.ListTasksReply{}, nil
	}
	payload := row.payload()
	now := time.Now().In(reportCST)
	progress := make(map[string]struct {
		Amount  int64
		Claimed uint32
	})
	var progressRows []struct {
		TaskID    uint64 `gorm:"column:task_id"`
		PeriodKey string `gorm:"column:period_key"`
		Amount    int64  `gorm:"column:amount"`
		Claimed   uint32 `gorm:"column:claimed_count"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("gacha_task.task_progress").
		Select("task_id, period_key, amount, claimed_count").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Scan(&progressRows).Error; err != nil {
		return nil, err
	}
	for _, item := range progressRows {
		progress[fmt.Sprintf("%d:%s", item.TaskID, item.PeriodKey)] = struct {
			Amount  int64
			Claimed uint32
		}{Amount: item.Amount, Claimed: item.Claimed}
	}
	out := &ops.ListTasksReply{Tasks: make([]*ops.TaskView, 0, len(payload.Tasks))}
	for _, task := range payload.Tasks {
		if in.Period != 0 && task.Period != int32(in.Period) {
			continue
		}
		key := fmt.Sprintf("%d:%s", task.TaskID, taskPeriodKey(ops.TaskPeriod(task.Period), now))
		item := progress[key]
		state := ops.TaskProgressState_TASK_PROGRESS_STATE_IN_PROGRESS
		if task.CycleLimit > 0 && item.Claimed >= task.CycleLimit {
			state = ops.TaskProgressState_TASK_PROGRESS_STATE_FINISHED
		} else if item.Amount >= task.Target {
			state = ops.TaskProgressState_TASK_PROGRESS_STATE_CLAIMABLE
		}
		out.Tasks = append(out.Tasks, &ops.TaskView{
			Definition: &ops.TaskDefinition{
				TaskId: task.TaskID, Version: task.Version, Name: task.Name,
				Period: ops.TaskPeriod(task.Period), Metric: ops.TaskMetric(task.Metric),
				Target: task.Target, CycleLimit: task.CycleLimit,
				RewardTemplateId: task.RewardTemplateID, RewardCount: task.RewardCount,
			},
			Progress: item.Amount,
			Claimed:  item.Claimed,
			State:    state,
		})
	}
	return out, nil
}

func taskPeriodKey(period ops.TaskPeriod, now time.Time) string {
	switch period {
	case ops.TaskPeriod_TASK_PERIOD_DAILY:
		return now.Format("2006-01-02")
	case ops.TaskPeriod_TASK_PERIOD_WEEKLY:
		year, week := now.ISOWeek()
		return fmt.Sprintf("%04d-W%02d", year, week)
	default:
		return "once"
	}
}
