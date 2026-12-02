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

type RequestTaskPlanPublicationLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRequestTaskPlanPublicationLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RequestTaskPlanPublicationLogic {
	return &RequestTaskPlanPublicationLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RequestTaskPlanPublicationLogic) RequestTaskPlanPublication(req *types.TaskPlanPublicationActionReq) (*types.TaskPlanApprovalResp, error) {
	hash, err := base64.StdEncoding.DecodeString(req.ExpectedConfigHash)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "expectedConfigHash invalid")
	}
	reply, err := l.svcCtx.OpsRpc.RequestTaskPlanPublication(l.ctx, &ops.RequestTaskPlanPublicationRequest{
		Version: uint64(req.Version), ExpectedConfigHash: hash, RequesterId: 1,
	})
	if err != nil {
		return nil, err
	}
	out := toTaskApproval(reply)
	return &out, nil
}
