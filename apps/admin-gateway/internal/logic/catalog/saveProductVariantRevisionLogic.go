package catalog

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveProductVariantRevisionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 保存 SKU 规格修订（catalog.product:write）
func NewSaveProductVariantRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveProductVariantRevisionLogic {
	return &SaveProductVariantRevisionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *SaveProductVariantRevisionLogic) SaveProductVariantRevision(req *types.SaveProductVariantRevisionReq) (resp *types.ProductResp, err error) {
	reply, err := l.svcCtx.CatalogRpc.SaveProductVariantRevision(l.ctx, &catalogpb.SaveProductVariantRevisionRequest{
		ProductId:       productIDValue(req.ProductId),
		ExpectedVersion: productVersionValue(req.ExpectedVersion),
		Product:         createProductRequestToProto(&req.Product),
	})
	if err != nil {
		return nil, err
	}
	return productToType(reply), nil
}
