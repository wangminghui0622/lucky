package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductLogic {
	return &GetProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查看商品（ACTIVE 读已发布快照，草稿读 live 数据）
func (l *GetProductLogic) GetProduct(in *catalog.GetProductRequest) (*catalog.Product, error) {
	if in == nil || in.ProductId == 0 {
		return nil, productInvalid("product_id is required")
	}
	product, err := l.svcCtx.Store.GetProduct(l.ctx, currentTenant(l.ctx), in.ProductId)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(product), nil
}
