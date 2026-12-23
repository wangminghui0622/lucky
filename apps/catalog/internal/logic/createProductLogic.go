package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateProductLogic {
	return &CreateProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 创建商品（DRAFT + version 1，选项/SKU 全量校验）
func (l *CreateProductLogic) CreateProduct(in *catalog.CreateProductRequest) (*catalog.Product, error) {
	alloc := newCatalogAllocator(l.ctx, l.svcCtx)
	product, err := buildProductFromCreateRequest(in, alloc)
	if err != nil {
		return nil, mapProductError(err)
	}
	productID, err := alloc("product")
	if err != nil {
		return nil, mapProductError(err)
	}
	product.ID = productID
	product.TenantID = int64(currentTenant(l.ctx))
	for i := range product.Options {
		product.Options[i].ProductID = productID
	}
	for i := range product.SKUs {
		product.SKUs[i].ProductID = productID
	}
	saved, err := l.svcCtx.Store.SaveProduct(l.ctx, product)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(saved), nil
}
