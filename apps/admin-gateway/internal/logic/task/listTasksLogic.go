package task

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTasksLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListTasksLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTasksLogic {
	return &ListTasksLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListTasksLogic) ListTasks(req *types.ListTasksReq) (*types.ListTasksResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListTasks(l.ctx, &ops.ListTasksRequest{
		TenantId: uint64(req.TenantId), UserId: uint64(req.UserId),
		PageSize: uint32(req.PageSize), PageToken: req.PageToken,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListTasksResp{Tasks: make([]types.TaskViewResp, 0, len(reply.Tasks)), NextPageToken: reply.NextPageToken}
	for _, view := range reply.Tasks {
		definition := types.TaskPlanTaskResp{}
		if view.Definition != nil {
			definition = types.TaskPlanTaskResp{
				TaskId: strconv.FormatUint(view.Definition.TaskId, 10), Version: strconv.FormatUint(view.Definition.Version, 10),
				Name: view.Definition.Name, Period: view.Definition.Period.String(), Metric: view.Definition.Metric.String(),
				Target: strconv.FormatInt(view.Definition.Target, 10), CycleLimit: view.Definition.CycleLimit,
				RewardTemplateId: view.Definition.RewardTemplateId, RewardCount: view.Definition.RewardCount,
			}
		}
		out.Tasks = append(out.Tasks, types.TaskViewResp{
			Definition: definition, Progress: strconv.FormatInt(view.Progress, 10),
			Claimed: view.Claimed, State: taskStateText(view.State),
		})
	}
	return out, nil
}

func taskStateText(state ops.TaskProgressState) string {
	switch state {
	case ops.TaskProgressState_TASK_PROGRESS_STATE_CLAIMABLE:
		return "可领取"
	case ops.TaskProgressState_TASK_PROGRESS_STATE_FINISHED:
		return "已完成"
	case ops.TaskProgressState_TASK_PROGRESS_STATE_IN_PROGRESS:
		return "进行中"
	default:
		return "-"
	}
}
