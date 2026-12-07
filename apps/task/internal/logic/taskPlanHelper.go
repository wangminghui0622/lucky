package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"
	"lucky/pkg/utils/tenantctx"
)

var taskCST = time.FixedZone("CST", 8*3600)

type taskPlanPayload struct {
	Tasks       []*taskPlanTask `json:"tasks"`
	Passes      []*taskPlanPass `json:"passes"`
	MemberTiers []*taskPlanTier `json:"memberTiers"`
}

type taskPlanTask struct {
	TaskID           uint64 `json:"taskId"`
	Version          uint64 `json:"version"`
	Name             string `json:"name"`
	Period           int32  `json:"period"`
	Metric           int32  `json:"metric"`
	Target           int64  `json:"target"`
	CycleLimit       uint32 `json:"cycleLimit"`
	RewardTemplateID string `json:"rewardTemplateId"`
	RewardCount      uint32 `json:"rewardCount"`
}

type taskPlanPass struct {
	PassID             uint64                `json:"passId"`
	Version            uint64                `json:"version"`
	Name               string                `json:"name"`
	XPPerLevel         int64                 `json:"xpPerLevel"`
	MaxLevel           uint32                `json:"maxLevel"`
	Rewards            []*taskPlanPassReward `json:"rewards"`
	XPPerSpendMinor    int64                 `json:"xpPerSpendMinor"`
	PremiumLine        int32                 `json:"premiumLine"`
	PremiumMemberLevel uint32                `json:"premiumMemberLevel"`
}

type taskPlanPassReward struct {
	Level            uint32 `json:"level"`
	Track            int32  `json:"track"`
	RewardTemplateID string `json:"rewardTemplateId"`
	RewardCount      uint32 `json:"rewardCount"`
}

type taskPlanTier struct {
	Level            uint32 `json:"level"`
	SpendMinor       int64  `json:"spendMinor"`
	RewardTemplateID string `json:"rewardTemplateId"`
	RewardCount      uint32 `json:"rewardCount"`
}

func taskTenant(ctx context.Context) uint64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func loadPublishedTaskPlan(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64) (*taskPlanPayload, error) {
	var row struct {
		ConfigBlob []byte `gorm:"column:config_blob"`
	}
	if err := svcCtx.DB.WithContext(ctx).
		Table("gacha_ops.task_plan_head AS h").
		Select("v.config_blob").
		Joins("JOIN gacha_ops.task_plan_version AS v ON v.tenant_id = h.tenant_id AND v.version = h.current_version").
		Where("h.singleton_id = 1 AND h.tenant_id = ? AND v.status = ?", tenant, taskPlanVersionStatusPublished).
		Limit(1).
		Scan(&row).Error; err != nil {
		return nil, err
	}
	blob := row.ConfigBlob
	if len(blob) == 0 {
		return &taskPlanPayload{}, nil
	}
	var payload taskPlanPayload
	if err := json.Unmarshal(blob, &payload); err != nil {
		return nil, err
	}
	return &payload, nil
}

func findTask(payload *taskPlanPayload, taskID, version uint64) *taskPlanTask {
	for _, item := range payload.Tasks {
		if item.TaskID == taskID && (version == 0 || item.Version == version) {
			return item
		}
	}
	return nil
}

func findPass(payload *taskPlanPayload, passID uint64) *taskPlanPass {
	for _, item := range payload.Passes {
		if item.PassID == passID {
			return item
		}
	}
	return nil
}

func findTier(payload *taskPlanPayload, level uint32) *taskPlanTier {
	for _, item := range payload.MemberTiers {
		if item.Level == level {
			return item
		}
	}
	return nil
}

func nowCST() time.Time {
	return time.Now().In(taskCST)
}

func taskPeriodKey(period task.TaskPeriod, now time.Time) string {
	switch period {
	case task.TaskPeriod_TASK_PERIOD_DAILY:
		return now.Format("2006-01-02")
	case task.TaskPeriod_TASK_PERIOD_WEEKLY:
		year, week := now.ISOWeek()
		return fmt.Sprintf("%04d-W%02d", year, week)
	default:
		return "once"
	}
}

func taskState(amount int64, claimed uint32, target int64, cycleLimit uint32) task.TaskProgressState {
	if cycleLimit > 0 && claimed >= cycleLimit {
		return task.TaskProgressState_TASK_PROGRESS_STATE_FINISHED
	}
	if amount >= target {
		return task.TaskProgressState_TASK_PROGRESS_STATE_CLAIMABLE
	}
	return task.TaskProgressState_TASK_PROGRESS_STATE_IN_PROGRESS
}
