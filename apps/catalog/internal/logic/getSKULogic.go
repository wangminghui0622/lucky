package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSKULogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetSKULogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSKULogic {
	return &GetSKULogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetSKULogic) GetSKU(in *catalog.GetSKURequest) (*catalog.SKU, error) {
	if in == nil || in.SkuId == 0 {
		return nil, productInvalid("sku_id is required")
	}
	sku, err := l.svcCtx.Store.GetSKU(l.ctx, currentTenant(l.ctx), in.SkuId)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapSKU(sku), nil
}
