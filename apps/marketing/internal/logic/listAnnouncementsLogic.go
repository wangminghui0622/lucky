package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListAnnouncementsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAnnouncementsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAnnouncementsLogic {
	return &ListAnnouncementsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListAnnouncementsLogic) ListAnnouncements(in *marketing.ListAnnouncementsRequest) (*marketing.ListAnnouncementsReply, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	page, size := pageParams(in.Page, in.PageSize)
	rows, total, err := l.svcCtx.Content.ListAnnouncements(l.ctx, uint64(tenant), page, size)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &marketing.ListAnnouncementsReply{Total: uint64(total)}
	for i := range rows {
		reply.Items = append(reply.Items, announcementToProto(&rows[i]))
	}
	return reply, nil
}

func pageParams(page, size uint32) (uint32, uint32) {
	if page == 0 {
		page = 1
	}
	if size == 0 {
		size = 15
	}
	if size > 100 {
		size = 100
	}
	return page, size
}
