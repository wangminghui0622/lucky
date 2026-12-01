package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsertBannerLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertBannerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertBannerLogic {
	return &UpsertBannerLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpsertBannerLogic) UpsertBanner(in *marketing.UpsertBannerRequest) (*marketing.Banner, error) {
	// todo: add your logic here and delete this line

	return &marketing.Banner{}, nil
}
