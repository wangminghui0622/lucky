package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListBannersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListBannersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBannersLogic {
	return &ListBannersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── Banner 列表 ──
func (l *ListBannersLogic) ListBanners(in *marketing.ListBannersRequest) (*marketing.ListBannersReply, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListBannersReply{}, nil
}
