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

type UpsertBannerLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertBannerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertBannerLogic {
	return &UpsertBannerLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpsertBannerLogic) UpsertBanner(in *marketing.UpsertBannerRequest) (*marketing.Banner, error) {
	if in.Banner == nil {
		return nil, status.Error(codes.InvalidArgument, "Banner 内容必填")
	}
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	item := in.Banner
	row := &store.BannerRow{
		ID: item.Id, Position: item.Position, Type: item.Type, Name: item.Name, ImageURL: item.ImageUrl,
		Visible: boolInt(item.Visible), TargetPoolID: item.TargetPoolId, PopupType: item.PopupType,
		PopupTargetType: item.PopupTargetType, PopupTargetID: item.PopupTargetId, PopupContent: item.PopupContent,
		TenantID: tenant,
	}
	saved, err := l.svcCtx.Content.UpsertBanner(l.ctx, row)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "Banner 不存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return bannerToProto(saved), nil
}
