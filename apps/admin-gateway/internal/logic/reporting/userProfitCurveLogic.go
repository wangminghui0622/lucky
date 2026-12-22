package reporting

import (
	"context"
	"strconv"
	"time"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	opspb "lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/types/known/timestamppb"
)

type UserProfitCurveLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserProfitCurveLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserProfitCurveLogic {
	return &UserProfitCurveLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func parseCurveTime(raw string) (*timestamppb.Timestamp, error) {
	if raw == "" {
		return nil, nil
	}
	if parsed, err := time.Parse(time.RFC3339Nano, raw); err == nil {
		return timestamppb.New(parsed), nil
	}
	if parsed, err := time.Parse("2006-01-02", raw); err == nil {
		return timestamppb.New(parsed), nil
	}
	return nil, status.Error(codes.InvalidArgument, "invalid timestamp")
}

func (l *UserProfitCurveLogic) Get(req *types.UserProfitCurveReq) (*types.UserProfitCurveResp, error) {
	if req.UserId == 0 {
		return nil, status.Error(codes.InvalidArgument, "userId required")
	}
	from, err := parseCurveTime(req.From)
	if err != nil {
		return nil, err
	}
	to, err := parseCurveTime(req.To)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.OpsRpc.QueryUserProfitCurve(l.ctx, &opspb.QueryUserProfitCurveRequest{
		TenantId: req.TenantId, UserId: req.UserId,
		Grain: opspb.TimeGrain(req.Grain), From: from, To: to,
	})
	if err != nil {
		return nil, err
	}
	out := &types.UserProfitCurveResp{DataReady: reply.DataReady, Points: make([]types.UserProfitCurvePointResp, 0, len(reply.Points))}
	for _, point := range reply.Points {
		if point == nil {
			continue
		}
		bucket := ""
		if point.BucketStart != nil {
			bucket = point.BucketStart.AsTime().UTC().Format(time.RFC3339)
		}
		out.Points = append(out.Points, types.UserProfitCurvePointResp{
			BucketStart: bucket, SpendMinor: strconv.FormatInt(point.SpendMinor, 10),
			AwardCostMinor: strconv.FormatInt(point.AwardCostMinor, 10),
			ProfitMinor:    strconv.FormatInt(point.ProfitMinor, 10), Currency: point.Currency,
		})
	}
	return out, nil
}
