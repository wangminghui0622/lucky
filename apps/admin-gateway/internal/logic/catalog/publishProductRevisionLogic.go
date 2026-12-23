package catalog

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishProductRevisionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发布商品修订（catalog.product:publish）
func NewPublishProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishProductRevisionLogic {
	return &PublishProductRevisionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishProductRevisionLogic) PublishProductRevision(req *types.PublishProductRevisionReq) (resp *types.ProductResp, err error) {
	reply, err := l.svcCtx.CatalogRpc.PublishProductRevision(l.ctx, &catalogpb.PublishProductRevisionRequest{
		ProductId:       productIDValue(req.ProductId),
		ExpectedVersion: productVersionValue(req.ExpectedVersion),
	})
	if err != nil {
		return nil, err
	}
	return productToType(reply), nil
}
