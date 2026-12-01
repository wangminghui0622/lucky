package logic

import (
	"context"
	"errors"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpdateBrandLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateBrandLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBrandLogic {
	return &UpdateBrandLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateBrandLogic) UpdateBrand(in *catalog.UpdateBrandRequest) (*catalog.Brand, error) {
	name := strings.TrimSpace(in.Name)
	if in.BrandId == 0 || name == "" || len([]rune(name)) > 128 {
		return nil, status.Error(codes.InvalidArgument, "品牌 ID 或名称无效")
	}
	logo := strings.TrimSpace(in.Logo)
	if len(logo) > 512 {
		return nil, status.Error(codes.InvalidArgument, "Logo 地址过长")
	}
	row, err := l.svcCtx.Store.UpdateBrand(l.ctx, currentTenant(l.ctx), in.BrandId, name, logo)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "品牌不存在")
	}
	if errors.Is(err, store.ErrDuplicate) {
		return nil, status.Error(codes.AlreadyExists, "品牌名称已存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &catalog.Brand{BrandId: row.ID, Name: row.Name, Logo: row.Logo}, nil
}
