package catalog

import (
	"context"
	"strings"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type AdminProductLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminProductLogic {
	return &AdminProductLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *AdminProductLogic) List(req *types.AdminProductListReq) (*types.AdminProductListResp, error) {
	page, size := pageParams(req.Page, req.PageSize)
	reply, err := l.svcCtx.CatalogRpc.ListAdminProducts(l.ctx, &catalogpb.ListAdminProductsRequest{
		Keyword:       req.Keyword,
		BrandId:       req.BrandId,
		SeriesId:      req.SeriesId,
		IpId:          req.IpId,
		SaleType:      req.SaleType,
		MinPriceMinor: req.MinPriceMinor,
		MaxPriceMinor: req.MaxPriceMinor,
		SortBy:        req.SortBy,
		SortOrder:     req.SortOrder,
		Page:          uint32(page),
		PageSize:      uint32(size),
		Status:        productStatusValue(req.Status),
	})
	if err != nil {
		return nil, err
	}
	out := &types.AdminProductListResp{
		Total:    reply.Total,
		Page:     reply.Page,
		PageSize: reply.PageSize,
		Products: make([]types.AdminProductItem, 0, len(reply.Products)),
	}
	for _, item := range reply.Products {
		out.Products = append(out.Products, adminProductToType(item))
	}
	return out, nil
}

func (l *AdminProductLogic) Get(productID uint64) (*types.AdminProductDetail, error) {
	reply, err := l.svcCtx.CatalogRpc.GetAdminProduct(l.ctx, &catalogpb.GetAdminProductRequest{ProductId: productID})
	if err != nil {
		return nil, err
	}
	out := &types.AdminProductDetail{
		Product:       adminProductToType(reply.Product),
		TotalStock:    reply.TotalStock,
		FrozenStock:   reply.FrozenStock,
		HalfBodyImage: reply.HalfBodyImage,
		ThumbUrl:      reply.ThumbUrl,
		DetailIntro:   reply.DetailIntro,
		DetailImages:  append([]string{}, reply.DetailImages...),
		DetailParams:  make([]types.AdminProductDetailParam, 0, len(reply.DetailParams)),
	}
	for _, param := range reply.DetailParams {
		out.DetailParams = append(out.DetailParams, types.AdminProductDetailParam{Name: param.Name, Value: param.Value})
	}
	return out, nil
}

func (l *AdminProductLogic) Create(req *types.CreateAdminProductReq) (*types.AdminProductItem, error) {
	reply, err := l.svcCtx.CatalogRpc.CreateAdminProduct(l.ctx, &catalogpb.CreateAdminProductRequest{
		ProductCode:     req.ProductCode,
		Title:           req.Title,
		IpId:            req.IpId,
		BrandId:         req.BrandId,
		SeriesId:        req.SeriesId,
		SaleType:        req.SaleType,
		CostAmountMinor: req.CostAmountMinor,
		SaleAmountMinor: req.SaleAmountMinor,
		CoverUrl:        req.CoverUrl,
		TotalStock:      req.TotalStock,
		FrozenStock:     req.FrozenStock,
		HalfBodyImage:   req.HalfBodyImage,
		ThumbUrl:        req.ThumbUrl,
		DetailIntro:     req.DetailIntro,
		DetailImages:    req.DetailImages,
		DetailParams:    adminDetailParamsToProto(req.DetailParams),
	})
	if err != nil {
		return nil, err
	}
	out := adminProductToType(reply)
	return &out, nil
}

func (l *AdminProductLogic) Update(req *types.UpdateAdminProductReq) (*types.AdminProductItem, error) {
	reply, err := l.svcCtx.CatalogRpc.UpdateAdminProduct(l.ctx, &catalogpb.UpdateAdminProductRequest{
		ProductId:       req.ProductId,
		Title:           req.Title,
		IpId:            req.IpId,
		BrandId:         req.BrandId,
		SeriesId:        req.SeriesId,
		SaleType:        req.SaleType,
		CostAmountMinor: req.CostAmountMinor,
		SaleAmountMinor: req.SaleAmountMinor,
		CoverUrl:        req.CoverUrl,
		TotalStock:      req.TotalStock,
		FrozenStock:     req.FrozenStock,
		HalfBodyImage:   req.HalfBodyImage,
		ThumbUrl:        req.ThumbUrl,
		DetailIntro:     req.DetailIntro,
		DetailImages:    req.DetailImages,
		DetailParams:    adminDetailParamsToProto(req.DetailParams),
	})
	if err != nil {
		return nil, err
	}
	out := adminProductToType(reply)
	return &out, nil
}

func (l *AdminProductLogic) Copy(req *types.CopyAdminProductReq) (*types.AdminProductItem, error) {
	reply, err := l.svcCtx.CatalogRpc.CopyAdminProduct(l.ctx, &catalogpb.CopyAdminProductRequest{ProductId: req.ProductId})
	if err != nil {
		return nil, err
	}
	out := adminProductToType(reply)
	return &out, nil
}

func productStatusValue(status string) catalogpb.ProductStatus {
	switch strings.ToUpper(strings.TrimSpace(status)) {
	case "1", "DRAFT", "PRODUCT_STATUS_DRAFT":
		return catalogpb.ProductStatus_PRODUCT_STATUS_DRAFT
	case "2", "ACTIVE", "PRODUCT_STATUS_ACTIVE":
		return catalogpb.ProductStatus_PRODUCT_STATUS_ACTIVE
	case "3", "ARCHIVED", "PRODUCT_STATUS_ARCHIVED":
		return catalogpb.ProductStatus_PRODUCT_STATUS_ARCHIVED
	default:
		return catalogpb.ProductStatus_PRODUCT_STATUS_UNSPECIFIED
	}
}

func adminProductToType(item *catalogpb.AdminProduct) types.AdminProductItem {
	if item == nil {
		return types.AdminProductItem{}
	}
	return types.AdminProductItem{
		ProductId:       item.ProductId,
		ProductCode:     item.ProductCode,
		Title:           item.Title,
		Status:          int32(item.Status),
		Version:         item.Version,
		IpId:            item.IpId,
		IpName:          item.IpName,
		BrandId:         item.BrandId,
		BrandName:       item.BrandName,
		SeriesId:        item.SeriesId,
		SeriesName:      item.SeriesName,
		SaleType:        item.SaleType,
		ShippedQuantity: item.ShippedQuantity,
		CostAmountMinor: item.CostAmountMinor,
		CoverUrl:        item.CoverUrl,
		SaleAmountMinor: item.SaleAmountMinor,
	}
}

func adminDetailParamsToProto(params []types.AdminProductDetailParam) []*catalogpb.ProductDetailParam {
	out := make([]*catalogpb.ProductDetailParam, 0, len(params))
	for _, param := range params {
		out = append(out, &catalogpb.ProductDetailParam{Name: param.Name, Value: param.Value})
	}
	return out
}
