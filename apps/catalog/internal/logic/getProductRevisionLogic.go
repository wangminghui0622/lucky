package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProductRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductRevisionLogic {
	return &GetProductRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 读取修订草稿
func (l *GetProductRevisionLogic) GetProductRevision(in *catalog.GetProductRevisionRequest) (*catalog.Product, error) {
	if in == nil || in.ProductId == 0 {
		return nil, productInvalid("product_id is required")
	}
	product, err := l.svcCtx.Store.GetProductRevision(l.ctx, currentTenant(l.ctx), in.ProductId)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(product), nil
}
