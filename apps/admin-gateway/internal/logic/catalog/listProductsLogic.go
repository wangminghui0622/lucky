package catalog

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListProductsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 商品列表（catalog.product:read，游标分页）
func NewListProductsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListProductsLogic {
	return &ListProductsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListProductsLogic) ListProducts(req *types.ListProductsReq) (resp *types.ListProductsResp, err error) {
	var afterProductID uint64
	if req != nil && req.AfterProductId > 0 {
		afterProductID = uint64(req.AfterProductId)
	}
	pageSize := uint32(20)
	if req != nil && req.PageSize > 0 {
		if req.PageSize > 100 {
			pageSize = 100
		} else {
			pageSize = uint32(req.PageSize)
		}
	}
	reply, err := l.svcCtx.CatalogRpc.ListProducts(l.ctx, &catalogpb.ListProductsRequest{
		AfterProductId: afterProductID,
		PageSize:       pageSize,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListProductsResp{
		Products:           make([]types.ProductSummaryResp, 0, len(reply.Products)),
		NextAfterProductId: strconv.FormatUint(reply.NextAfterProductId, 10),
	}
	for _, item := range reply.Products {
		if item == nil {
			continue
		}
		out.Products = append(out.Products, types.ProductSummaryResp{
			ProductId:   strconv.FormatUint(item.ProductId, 10),
			ProductCode: item.ProductCode,
			Title:       item.Title,
			Status:      item.Status.String(),
			Version:     strconv.FormatUint(item.Version, 10),
		})
	}
	return out, nil
}
