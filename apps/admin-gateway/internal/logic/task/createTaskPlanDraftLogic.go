package task

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreateTaskPlanDraftLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateTaskPlanDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateTaskPlanDraftLogic {
	return &CreateTaskPlanDraftLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateTaskPlanDraftLogic) CreateTaskPlanDraft(req *types.CreateTaskPlanDraftReq) (*types.TaskPlanResp, error) {
	if err := validateTaskPlanContent(req); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	expected, err := strconv.ParseUint(req.ExpectedLatestVersion, 10, 64)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "expectedLatestVersion invalid")
	}
	plan, err := l.svcCtx.OpsRpc.CreateTaskPlanDraft(l.ctx, &ops.CreateTaskPlanDraftRequest{
		ExpectedLatestVersion: expected,
		Tasks:                 buildTaskDefinitions(req.Tasks),
		Passes:                buildPassSeasons(req.Passes),
		MemberTiers:           buildMemberTiers(req.MemberTiers),
	})
	if err != nil {
		return nil, err
	}
	out := toTaskPlan(plan)
	return &out, nil
}
