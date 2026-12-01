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

type GetAnnouncementLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetAnnouncementLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAnnouncementLogic {
	return &GetAnnouncementLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetAnnouncementLogic) GetAnnouncement(in *marketing.GetAnnouncementRequest) (*marketing.Announcement, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	row, err := l.svcCtx.Content.GetAnnouncement(l.ctx, uint64(tenant), in.Id)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "公告不存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return announcementToProto(row), nil
}
