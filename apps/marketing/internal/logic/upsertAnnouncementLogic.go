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

type UpsertAnnouncementLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertAnnouncementLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertAnnouncementLogic {
	return &UpsertAnnouncementLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpsertAnnouncementLogic) UpsertAnnouncement(in *marketing.UpsertAnnouncementRequest) (*marketing.Announcement, error) {
	if in.Announcement == nil {
		return nil, status.Error(codes.InvalidArgument, "公告内容必填")
	}
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	item := in.Announcement
	row := &store.AnnouncementRow{
		ID: item.Id, Title: item.Title, Type: item.Type, PublishAt: timeFromMillis(item.PublishAtUnixMillis),
		Visible: boolInt(item.Visible), JumpType: item.JumpType, JumpTarget: item.JumpTarget,
		Content: item.Content, TenantID: tenant,
	}
	saved, err := l.svcCtx.Content.UpsertAnnouncement(l.ctx, row)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "公告不存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return announcementToProto(saved), nil
}

func boolInt(value bool) int64 {
	if value {
		return 1
	}
	return 0
}
