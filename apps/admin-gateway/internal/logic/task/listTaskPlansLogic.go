package task

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTaskPlansLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListTaskPlansLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTaskPlansLogic {
	return &ListTaskPlansLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListTaskPlansLogic) ListTaskPlans(req *types.ListTaskPlansReq) (*types.ListTaskPlansResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListTaskPlans(l.ctx, &ops.ListTaskPlansRequest{
		AfterVersion: uint64(req.AfterVersion), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListTaskPlansResp{Plans: make([]types.TaskPlanResp, 0, len(reply.Plans))}
	for _, plan := range reply.Plans {
		out.Plans = append(out.Plans, toTaskPlan(plan))
	}
	if reply.NextAfterVersion > 0 {
		out.NextAfterVersion = strconv.FormatUint(reply.NextAfterVersion, 10)
	}
	return out, nil
}
