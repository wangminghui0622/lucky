package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishProductLogic {
	return &PublishProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 首次发布（DRAFT→ACTIVE，激活 SKU、版本前移并落快照，已发布重试幂等）
func (l *PublishProductLogic) PublishProduct(in *catalog.PublishProductRequest) (*catalog.Product, error) {
	if in == nil || in.ProductId == 0 || in.ExpectedVersion == 0 {
		return nil, productInvalid("product_id and expected_version are required")
	}
	product, err := l.svcCtx.Store.PublishProduct(l.ctx, currentTenant(l.ctx), in.ProductId, in.ExpectedVersion)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(product), nil
}
