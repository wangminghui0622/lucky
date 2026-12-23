package catalog

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProductRevisionLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 查看商品修订（catalog.product:read）
func NewGetProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductRevisionLogic {
	return &GetProductRevisionLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetProductRevisionLogic) GetProductRevision(req *types.GetProductRevisionReq) (resp *types.ProductResp, err error) {
	reply, err := l.svcCtx.CatalogRpc.GetProductRevision(l.ctx, &catalogpb.GetProductRevisionRequest{
		ProductId: productIDValue(req.ProductId),
	})
	if err != nil {
		return nil, err
	}
	return productToType(reply), nil
}
