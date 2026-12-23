package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPublishedProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPublishedProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPublishedProductLogic {
	return &GetPublishedProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 获取已发布快照，不含草稿与历史版本
func (l *GetPublishedProductLogic) GetPublishedProduct(in *catalog.GetPublishedProductRequest) (*catalog.Product, error) {
	if in == nil || in.ProductId == 0 || in.Version == 0 {
		return nil, productInvalid("product_id and version are required")
	}
	product, err := l.svcCtx.Store.GetPublishedProduct(l.ctx, currentTenant(l.ctx), in.ProductId, in.Version)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(product), nil
}
