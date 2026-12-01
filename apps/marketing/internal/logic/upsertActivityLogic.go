package logic

import (
	"context"
	"errors"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpsertActivityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertActivityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertActivityLogic {
	return &UpsertActivityLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpsertActivityLogic) UpsertActivity(in *marketing.UpsertActivityRequest) (*marketing.Activity, error) {
	if in.Activity == nil {
		return nil, status.Error(codes.InvalidArgument, "活动内容必填")
	}
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	item := in.Activity
	row := &store.ActivityRow{
		ID: item.Id, ActivityKey: item.ActivityKey, Name: item.Name, Description: item.Description,
		Protocol: item.Protocol, Enabled: boolInt(item.Enabled), StartAt: timeFromMillis(item.StartAtUnixMillis),
		EndAt: timeFromMillis(item.EndAtUnixMillis), DailyStart: item.DailyStart, DailyEnd: item.DailyEnd,
		ImagesJSON: mustJSON(item.Images), ImageMapJSON: mustJSON(item.ImageMap), ParamsJSON: mustJSON(item.Params),
		TenantID: tenant,
	}
	saved, err := l.svcCtx.Content.UpsertActivity(l.ctx, row)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "活动不存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return activityToProto(saved), nil
}
