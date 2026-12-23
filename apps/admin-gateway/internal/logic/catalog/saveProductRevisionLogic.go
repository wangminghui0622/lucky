package catalog

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveProductRevisionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 保存商品修订（catalog.product:write，同参数幂等）
func NewSaveProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveProductRevisionLogic {
	return &SaveProductRevisionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveProductRevisionLogic) SaveProductRevision(req *types.SaveProductRevisionReq) (resp *types.ProductResp, err error) {
	skus := make([]*catalogpb.ReviseSKUInput, 0, len(req.Skus))
	for _, sku := range req.Skus {
		skus = append(skus, reviseSKUToProto(sku))
	}
	reply, err := l.svcCtx.CatalogRpc.SaveProductRevision(l.ctx, &catalogpb.SaveProductRevisionRequest{
		ProductId:       productIDValue(req.ProductId),
		ExpectedVersion: productVersionValue(req.ExpectedVersion),
		Title:           req.Title,
		Skus:            skus,
	})
	if err != nil {
		return nil, err
	}
	return productToType(reply), nil
}
