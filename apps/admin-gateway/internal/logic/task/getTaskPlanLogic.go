package task

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTaskPlanLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTaskPlanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskPlanLogic {
	return &GetTaskPlanLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetTaskPlanLogic) GetTaskPlan(req *types.GetTaskPlanReq) (*types.TaskPlanResp, error) {
	plan, err := l.svcCtx.OpsRpc.GetTaskPlan(l.ctx, &ops.GetTaskPlanRequest{Version: uint64(req.Version)})
	if err != nil {
		return nil, err
	}
	out := toTaskPlan(plan)
	return &out, nil
}
