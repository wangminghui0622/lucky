package download

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type TaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TaskLogic {
	return &TaskLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func tenant(ctx context.Context) uint64 {
	if value, err := tenantctx.FromContext(ctx); err == nil && value > 0 {
		return uint64(value)
	}
	return 1
}

func toTask(task *ops.ExportTask) types.ExportTaskResp {
	return types.ExportTaskResp{
		Id: strconv.FormatUint(task.Id, 10), TaskType: task.TaskType, TaskName: task.TaskName,
		Status: task.Status.String(), Progress: task.Progress, Filename: task.Filename, Params: task.Params,
		FileSize: task.FileSize, FailureReason: task.FailureReason,
		CreatedAtUnixMillis: strconv.FormatInt(task.CreatedAtUnixMillis, 10),
		UpdatedAtUnixMillis: strconv.FormatInt(task.UpdatedAtUnixMillis, 10),
	}
}

func (l *TaskLogic) List(req *types.ListExportTasksReq) (*types.ListExportTasksResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListExportTasks(l.ctx, &ops.ListExportTasksRequest{
		TenantId: tenant(l.ctx), TaskType: req.TaskType, Status: ops.ExportTaskStatus(req.Status),
		Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListExportTasksResp{Items: make([]types.ExportTaskResp, 0, len(reply.Items)), Total: strconv.FormatUint(reply.Total, 10)}
	for _, item := range reply.Items {
		out.Items = append(out.Items, toTask(item))
	}
	return out, nil
}

func (l *TaskLogic) Retry(id int64) (*types.ExportTaskResp, error) {
	task, err := l.svcCtx.OpsRpc.RetryExportTask(l.ctx, &ops.RetryExportTaskRequest{TenantId: tenant(l.ctx), Id: uint64(id)})
	if err != nil {
		return nil, err
	}
	out := toTask(task)
	return &out, nil
}

func (l *TaskLogic) Get(id int64) (*ops.ExportTask, error) {
	return l.svcCtx.OpsRpc.GetExportTask(l.ctx, &ops.GetExportTaskRequest{TenantId: tenant(l.ctx), Id: uint64(id)})
}
