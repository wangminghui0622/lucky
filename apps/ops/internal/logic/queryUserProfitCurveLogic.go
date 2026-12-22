package logic

import (
	"context"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type QueryUserProfitCurveLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQueryUserProfitCurveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QueryUserProfitCurveLogic {
	return &QueryUserProfitCurveLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *QueryUserProfitCurveLogic) QueryUserProfitCurve(in *ops.QueryUserProfitCurveRequest) (*ops.QueryUserProfitCurveReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	if tenant == 0 || in.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant_id and user_id are required")
	}
	switch in.Grain {
	case ops.TimeGrain_TIME_GRAIN_HOUR, ops.TimeGrain_TIME_GRAIN_DAY, ops.TimeGrain_TIME_GRAIN_MONTH:
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid time grain")
	}
	if in.From == nil || in.To == nil {
		return nil, status.Error(codes.InvalidArgument, "from and to are required")
	}
	from := in.From.AsTime()
	to := in.To.AsTime()
	if !from.Before(to) {
		return nil, status.Error(codes.InvalidArgument, "from must be before to")
	}
	_ = time.Now
	// The dynamic per-user profit projection has not been migrated for this
	// deployment yet (matches the reference server behavior): report the
	// response as not ready instead of fabricating zeros.
	return &ops.QueryUserProfitCurveReply{DataReady: false}, nil
}
