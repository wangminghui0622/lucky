package catalog

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishProductLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 首次发布商品（catalog.product:publish）
func NewPublishProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishProductLogic {
	return &PublishProductLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishProductLogic) PublishProduct(req *types.PublishProductReq) (resp *types.ProductResp, err error) {
	reply, err := l.svcCtx.CatalogRpc.PublishProduct(l.ctx, &catalogpb.PublishProductRequest{
		ProductId:       productIDValue(req.ProductId),
		ExpectedVersion: productVersionValue(req.ExpectedVersion),
	})
	if err != nil {
		return nil, err
	}
	return productToType(reply), nil
}
