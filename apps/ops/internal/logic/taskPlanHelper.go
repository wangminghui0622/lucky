package logic

import (
	"context"
	"crypto/sha256"
	"encoding/json"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"
)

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

type taskPlanRow struct {
	Version     uint64     `gorm:"column:version"`
	Status      uint32     `gorm:"column:status"`
	ConfigHash  []byte     `gorm:"column:config_hash"`
	ConfigBlob  []byte     `gorm:"column:config_blob"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	PublishedAt *time.Time `gorm:"column:published_at"`
}

func encodeTaskPlanPayload(tasks []*ops.TaskDefinition, passes []*ops.PassSeason, tiers []*ops.MemberTier) ([]byte, []byte) {
	payload := &taskPlanPayload{
		Tasks:       make([]*taskPlanTask, 0, len(tasks)),
		Passes:      make([]*taskPlanPass, 0, len(passes)),
		MemberTiers: make([]*taskPlanTier, 0, len(tiers)),
	}
	for _, task := range tasks {
		payload.Tasks = append(payload.Tasks, &taskPlanTask{
			TaskID: task.TaskId, Version: task.Version, Name: task.Name, Period: int32(task.Period),
			Metric: int32(task.Metric), Target: task.Target, CycleLimit: task.CycleLimit,
			RewardTemplateID: task.RewardTemplateId, RewardCount: task.RewardCount,
		})
	}
	for _, pass := range passes {
		item := &taskPlanPass{
			PassID: pass.PassId, Version: pass.Version, Name: pass.Name,
			XPPerLevel: pass.XpPerLevel, MaxLevel: pass.MaxLevel,
			XPPerSpendMinor: pass.XpPerSpendMinor, PremiumLine: int32(pass.PremiumLine),
			PremiumMemberLevel: pass.PremiumMemberLevel,
			Rewards:            make([]*taskPlanPassReward, 0, len(pass.Rewards)),
		}
		for _, reward := range pass.Rewards {
			item.Rewards = append(item.Rewards, &taskPlanPassReward{
				Level: reward.Level, Track: int32(reward.Track),
				RewardTemplateID: reward.RewardTemplateId, RewardCount: reward.RewardCount,
			})
		}
		payload.Passes = append(payload.Passes, item)
	}
	for _, tier := range tiers {
		payload.MemberTiers = append(payload.MemberTiers, &taskPlanTier{
			Level: tier.Level, SpendMinor: tier.SpendMinor,
			RewardTemplateID: tier.RewardTemplateId, RewardCount: tier.RewardCount,
		})
	}
	raw, _ := json.Marshal(payload)
	sum := sha256.Sum256(raw)
	return raw, sum[:]
}

func (r *taskPlanRow) toProto(payload *taskPlanPayload) *ops.TaskPlan {
	status := ops.TaskPlanStatus_TASK_PLAN_STATUS_DRAFT
	switch r.Status {
	case TaskPlanVersionStatusPublished:
		status = ops.TaskPlanStatus_TASK_PLAN_STATUS_PUBLISHED
	case TaskPlanVersionStatusRetired:
		status = ops.TaskPlanStatus_TASK_PLAN_STATUS_RETIRED
	}
	plan := &ops.TaskPlan{
		Version: r.Version, Status: status, ConfigHash: r.ConfigHash,
		CreatedAtUnixMillis: r.CreatedAt.UnixMilli(),
	}
	if r.PublishedAt != nil {
		plan.PublishedAtUnixMillis = r.PublishedAt.UnixMilli()
	}
	if payload == nil {
		return plan
	}
	for _, task := range payload.Tasks {
		plan.Tasks = append(plan.Tasks, &ops.TaskDefinition{
			TaskId: task.TaskID, Version: task.Version, Name: task.Name,
			Period: ops.TaskPeriod(task.Period), Metric: ops.TaskMetric(task.Metric),
			Target: task.Target, CycleLimit: task.CycleLimit,
			RewardTemplateId: task.RewardTemplateID, RewardCount: task.RewardCount,
		})
	}
	for _, pass := range payload.Passes {
		item := &ops.PassSeason{
			PassId: pass.PassID, Version: pass.Version, Name: pass.Name,
			XpPerLevel: pass.XPPerLevel, MaxLevel: pass.MaxLevel,
			XpPerSpendMinor: pass.XPPerSpendMinor, PremiumLine: ops.PassPremiumLine(pass.PremiumLine),
			PremiumMemberLevel: pass.PremiumMemberLevel,
		}
		for _, reward := range pass.Rewards {
			item.Rewards = append(item.Rewards, &ops.PassReward{
				Level: reward.Level, Track: ops.PassTrack(reward.Track),
				RewardTemplateId: reward.RewardTemplateID, RewardCount: reward.RewardCount,
			})
		}
		plan.Passes = append(plan.Passes, item)
	}
	for _, tier := range payload.MemberTiers {
		plan.MemberTiers = append(plan.MemberTiers, &ops.MemberTier{
			Level: tier.Level, SpendMinor: tier.SpendMinor,
			RewardTemplateId: tier.RewardTemplateID, RewardCount: tier.RewardCount,
		})
	}
	return plan
}

func (r *taskPlanRow) payload() *taskPlanPayload {
	if len(r.ConfigBlob) == 0 {
		return &taskPlanPayload{}
	}
	var payload taskPlanPayload
	if json.Unmarshal(r.ConfigBlob, &payload) != nil {
		return &taskPlanPayload{}
	}
	return &payload
}

func loadTaskPlanRow(ctx context.Context, svcCtx *svc.ServiceContext, tenant, version uint64) (*taskPlanRow, error) {
	var row taskPlanRow
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT version, status, config_hash, config_blob, created_at, published_at
		FROM task_plan_version WHERE tenant_id=? AND version=?`, tenant, version).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.Version == 0 {
		return nil, nil
	}
	return &row, nil
}
