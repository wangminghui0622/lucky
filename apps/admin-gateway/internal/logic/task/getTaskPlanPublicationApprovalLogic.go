package task

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetTaskPlanPublicationApprovalLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetTaskPlanPublicationApprovalLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskPlanPublicationApprovalLogic {
	return &GetTaskPlanPublicationApprovalLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetTaskPlanPublicationApprovalLogic) GetTaskPlanPublicationApproval(req *types.GetTaskPlanReq) (*types.TaskPlanApprovalResp, error) {
	reply, err := l.svcCtx.OpsRpc.GetTaskPlanPublicationApproval(l.ctx, &ops.GetTaskPlanPublicationApprovalRequest{Version: uint64(req.Version)})
	if err != nil {
		return nil, err
	}
	out := toTaskApproval(reply)
	return &out, nil
}
