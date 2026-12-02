package task

import (
	"context"
	"encoding/base64"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PublishTaskPlanLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishTaskPlanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishTaskPlanLogic {
	return &PublishTaskPlanLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PublishTaskPlanLogic) PublishTaskPlan(req *types.TaskPlanPublicationActionReq) (*types.TaskPlanResp, error) {
	hash, err := base64.StdEncoding.DecodeString(req.ExpectedConfigHash)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "expectedConfigHash invalid")
	}
	plan, err := l.svcCtx.OpsRpc.PublishTaskPlan(l.ctx, &ops.PublishTaskPlanRequest{
		Version: uint64(req.Version), ExpectedConfigHash: hash,
	})
	if err != nil {
		return nil, err
	}
	out := toTaskPlan(plan)
	return &out, nil
}
