package logic

import (
	"context"
	"errors"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CopyAdminProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCopyAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CopyAdminProductLogic {
	return &CopyAdminProductLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// 复制商品
func (l *CopyAdminProductLogic) CopyAdminProduct(in *catalog.CopyAdminProductRequest) (*catalog.AdminProduct, error) {
	if in.ProductId == 0 {
		return nil, status.Error(codes.InvalidArgument, "商品 ID 无效")
	}
	tenant := currentTenant(l.ctx)
	source, err := l.svcCtx.Store.GetAdminProduct(l.ctx, tenant, in.ProductId)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "商品不存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	row := &store.AdminProductRow{
		ProductCode:     generateProductCode(),
		Title:           copyTitle(source.Title),
		Status:          int32(catalog.ProductStatus_PRODUCT_STATUS_DRAFT),
		Version:         1,
		IPID:            source.IPID,
		BrandID:         source.BrandID,
		SeriesID:        source.SeriesID,
		SaleType:        source.SaleType,
		CostAmountMinor: source.CostAmountMinor,
		CoverURL:        source.CoverURL,
		AdminJSON:       source.AdminJSON,
		TenantID:        int64(tenant),
	}
	saved, err := l.svcCtx.Store.CreateAdminProduct(l.ctx, row)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return adminProductToProto(saved), nil
}

func copyTitle(title string) string {
	suffix := "-副本"
	runes := []rune(title)
	if len(runes) <= 255-len([]rune(suffix)) {
		return title + suffix
	}
	return string(runes[:255-len([]rune(suffix))]) + suffix
}
