package task

import (
	"encoding/base64"
	"fmt"
	"strconv"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
)

func parseUint64(value string) uint64 {
	number, _ := strconv.ParseUint(value, 10, 64)
	return number
}

func parseInt64(value string) int64 {
	number, _ := strconv.ParseInt(value, 10, 64)
	return number
}

func parseTaskPeriod(value string) ops.TaskPeriod {
	switch value {
	case "TASK_PERIOD_ONCE":
		return ops.TaskPeriod_TASK_PERIOD_ONCE
	case "TASK_PERIOD_DAILY":
		return ops.TaskPeriod_TASK_PERIOD_DAILY
	case "TASK_PERIOD_WEEKLY":
		return ops.TaskPeriod_TASK_PERIOD_WEEKLY
	default:
		return ops.TaskPeriod_TASK_PERIOD_UNSPECIFIED
	}
}

func parseTaskMetric(value string) ops.TaskMetric {
	switch value {
	case "TASK_METRIC_DRAW_COUNT":
		return ops.TaskMetric_TASK_METRIC_DRAW_COUNT
	case "TASK_METRIC_DRAW_SPEND_MINOR":
		return ops.TaskMetric_TASK_METRIC_DRAW_SPEND_MINOR
	case "TASK_METRIC_LOGIN":
		return ops.TaskMetric_TASK_METRIC_LOGIN
	case "TASK_METRIC_RECHARGE_MINOR":
		return ops.TaskMetric_TASK_METRIC_RECHARGE_MINOR
	case "TASK_METRIC_SIGN_IN":
		return ops.TaskMetric_TASK_METRIC_SIGN_IN
	default:
		return ops.TaskMetric_TASK_METRIC_UNSPECIFIED
	}
}

func parsePassTrack(value string) ops.PassTrack {
	switch value {
	case "PASS_TRACK_FREE":
		return ops.PassTrack_PASS_TRACK_FREE
	case "PASS_TRACK_PREMIUM":
		return ops.PassTrack_PASS_TRACK_PREMIUM
	default:
		return ops.PassTrack_PASS_TRACK_UNSPECIFIED
	}
}

func parsePassPremiumLine(value string) ops.PassPremiumLine {
	switch value {
	case "PASS_PREMIUM_LINE_PAYMENT":
		return ops.PassPremiumLine_PASS_PREMIUM_LINE_PAYMENT
	case "PASS_PREMIUM_LINE_MEMBER":
		return ops.PassPremiumLine_PASS_PREMIUM_LINE_MEMBER
	default:
		return ops.PassPremiumLine_PASS_PREMIUM_LINE_UNSPECIFIED
	}
}

func buildTaskDefinitions(rows []types.TaskPlanTaskReq) []*ops.TaskDefinition {
	out := make([]*ops.TaskDefinition, 0, len(rows))
	for _, row := range rows {
		out = append(out, &ops.TaskDefinition{
			TaskId: parseUint64(row.TaskId), Version: parseUint64(row.Version), Name: row.Name,
			Period: parseTaskPeriod(row.Period), Metric: parseTaskMetric(row.Metric),
			Target: parseInt64(row.Target), CycleLimit: row.CycleLimit,
			RewardTemplateId: row.RewardTemplateId, RewardCount: row.RewardCount,
		})
	}
	return out
}

func buildPassSeasons(rows []types.TaskPlanPassReq) []*ops.PassSeason {
	out := make([]*ops.PassSeason, 0, len(rows))
	for _, row := range rows {
		item := &ops.PassSeason{
			PassId: parseUint64(row.PassId), Version: parseUint64(row.Version), Name: row.Name,
			XpPerLevel: parseInt64(row.XpPerLevel), MaxLevel: row.MaxLevel,
			XpPerSpendMinor: parseInt64(row.XpPerSpendMinor),
			PremiumLine:     parsePassPremiumLine(row.PremiumLine), PremiumMemberLevel: row.PremiumMemberLevel,
		}
		for _, reward := range row.Rewards {
			item.Rewards = append(item.Rewards, &ops.PassReward{
				Level: reward.Level, Track: parsePassTrack(reward.Track),
				RewardTemplateId: reward.RewardTemplateId, RewardCount: reward.RewardCount,
			})
		}
		out = append(out, item)
	}
	return out
}

func buildMemberTiers(rows []types.TaskPlanMemberTierReq) []*ops.MemberTier {
	out := make([]*ops.MemberTier, 0, len(rows))
	for _, row := range rows {
		out = append(out, &ops.MemberTier{
			Level: row.Level, SpendMinor: parseInt64(row.SpendMinor),
			RewardTemplateId: row.RewardTemplateId, RewardCount: row.RewardCount,
		})
	}
	return out
}

func toTaskPlan(plan *ops.TaskPlan) types.TaskPlanResp {
	out := types.TaskPlanResp{
		Status: plan.Status.String(), ConfigHash: base64.StdEncoding.EncodeToString(plan.ConfigHash),
		Tasks:       make([]types.TaskPlanTaskResp, 0, len(plan.Tasks)),
		Passes:      make([]types.TaskPlanPassResp, 0, len(plan.Passes)),
		MemberTiers: make([]types.TaskPlanMemberTierResp, 0, len(plan.MemberTiers)),
	}
	if plan.Version > 0 {
		out.Version = strconv.FormatUint(plan.Version, 10)
	}
	if plan.CreatedAtUnixMillis > 0 {
		out.CreatedAtUnixMillis = strconv.FormatInt(plan.CreatedAtUnixMillis, 10)
	}
	if plan.PublishedAtUnixMillis > 0 {
		out.PublishedAtUnixMillis = strconv.FormatInt(plan.PublishedAtUnixMillis, 10)
	}
	for _, task := range plan.Tasks {
		out.Tasks = append(out.Tasks, types.TaskPlanTaskResp{
			TaskId: strconv.FormatUint(task.TaskId, 10), Version: strconv.FormatUint(task.Version, 10),
			Name: task.Name, Period: task.Period.String(), Metric: task.Metric.String(),
			Target: strconv.FormatInt(task.Target, 10), CycleLimit: task.CycleLimit,
			RewardTemplateId: task.RewardTemplateId, RewardCount: task.RewardCount,
		})
	}
	for _, pass := range plan.Passes {
		item := types.TaskPlanPassResp{
			PassId: strconv.FormatUint(pass.PassId, 10), Version: strconv.FormatUint(pass.Version, 10),
			Name: pass.Name, XpPerLevel: strconv.FormatInt(pass.XpPerLevel, 10), MaxLevel: pass.MaxLevel,
			XpPerSpendMinor: strconv.FormatInt(pass.XpPerSpendMinor, 10),
			PremiumLine:     pass.PremiumLine.String(), PremiumMemberLevel: pass.PremiumMemberLevel,
			Rewards: make([]types.PassRewardResp, 0, len(pass.Rewards)),
		}
		for _, reward := range pass.Rewards {
			item.Rewards = append(item.Rewards, types.PassRewardResp{
				Level: reward.Level, Track: reward.Track.String(),
				RewardTemplateId: reward.RewardTemplateId, RewardCount: reward.RewardCount,
			})
		}
		out.Passes = append(out.Passes, item)
	}
	for _, tier := range plan.MemberTiers {
		out.MemberTiers = append(out.MemberTiers, types.TaskPlanMemberTierResp{
			Level: tier.Level, SpendMinor: strconv.FormatInt(tier.SpendMinor, 10),
			RewardTemplateId: tier.RewardTemplateId, RewardCount: tier.RewardCount,
		})
	}
	return out
}

func toTaskApproval(value *ops.TaskPlanPublicationApproval) types.TaskPlanApprovalResp {
	return types.TaskPlanApprovalResp{
		Version:               strconv.FormatUint(value.Version, 10),
		ConfigHash:            base64.StdEncoding.EncodeToString(value.ConfigHash),
		RequesterId:           strconv.FormatUint(value.RequesterId, 10),
		ApproverId:            strconv.FormatUint(value.ApproverId, 10),
		Approved:              value.Approved,
		RequestedAtUnixMillis: formatMillis(value.RequestedAtUnixMillis),
		ApprovedAtUnixMillis:  formatMillis(value.ApprovedAtUnixMillis),
	}
}

func formatMillis(value int64) string {
	if value <= 0 {
		return ""
	}
	return strconv.FormatInt(value, 10)
}

func validateTaskPlanContent(req *types.CreateTaskPlanDraftReq) error {
	if len(req.Tasks)+len(req.Passes)+len(req.MemberTiers) == 0 {
		return fmt.Errorf("任务计划不能为空")
	}
	return nil
}
