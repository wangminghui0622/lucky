package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsertAnnouncementLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertAnnouncementLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertAnnouncementLogic {
	return &UpsertAnnouncementLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpsertAnnouncementLogic) UpsertAnnouncement(in *marketing.UpsertAnnouncementRequest) (*marketing.Announcement, error) {
	// todo: add your logic here and delete this line

	return &marketing.Announcement{}, nil
}
