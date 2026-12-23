package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishProductRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishProductRevisionLogic {
	return &PublishProductRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 发布修订（版本前移至 expected+1，已发布重试幂等）
func (l *PublishProductRevisionLogic) PublishProductRevision(in *catalog.PublishProductRevisionRequest) (*catalog.Product, error) {
	if in == nil || in.ProductId == 0 || in.ExpectedVersion < 2 {
		return nil, productInvalid("product_id and expected_version are required")
	}
	product, err := l.svcCtx.Store.PublishRevision(l.ctx, currentTenant(l.ctx), in.ProductId, in.ExpectedVersion)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(product), nil
}
