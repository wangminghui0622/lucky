package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListProductsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListProductsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListProductsLogic {
	return &ListProductsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 商品列表（游标分页，摘要）
func (l *ListProductsLogic) ListProducts(in *catalog.ListProductsRequest) (*catalog.ListProductsReply, error) {
	if in == nil {
		return nil, productInvalid("request is required")
	}
	pageSize := in.PageSize
	if pageSize == 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	rows, err := l.svcCtx.Store.ListProducts(l.ctx, currentTenant(l.ctx), in.AfterProductId, pageSize+1)
	if err != nil {
		return nil, mapProductError(err)
	}
	nextAfterProductID := uint64(0)
	if len(rows) > int(pageSize) {
		rows = rows[:pageSize]
		nextAfterProductID = rows[len(rows)-1].ID
	}
	reply := &catalog.ListProductsReply{
		Products:           make([]*catalog.ProductSummary, 0, len(rows)),
		NextAfterProductId: nextAfterProductID,
	}
	for _, row := range rows {
		reply.Products = append(reply.Products, &catalog.ProductSummary{
			ProductId: row.ID, ProductCode: row.Code, Title: row.Title,
			Status: catalog.ProductStatus(row.Status), Version: row.Version,
		})
	}
	return reply, nil
}
