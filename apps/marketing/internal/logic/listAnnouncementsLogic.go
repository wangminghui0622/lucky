package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAnnouncementsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAnnouncementsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAnnouncementsLogic {
	return &ListAnnouncementsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 公告列表 ──
func (l *ListAnnouncementsLogic) ListAnnouncements(in *marketing.ListAnnouncementsRequest) (*marketing.ListAnnouncementsReply, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListAnnouncementsReply{}, nil
}
