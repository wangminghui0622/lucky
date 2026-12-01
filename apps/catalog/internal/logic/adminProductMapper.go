package logic

import (
	"encoding/json"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
)

func adminProductToProto(row *store.AdminProductRow) *catalog.AdminProduct {
	if row == nil {
		return nil
	}
	extra := row.Extra()
	return &catalog.AdminProduct{
		ProductId:       row.ID,
		ProductCode:     row.ProductCode,
		Title:           row.Title,
		Status:          catalog.ProductStatus(row.Status),
		Version:         row.Version,
		IpId:            row.IPID,
		IpName:          row.IPName,
		BrandId:         row.BrandID,
		BrandName:       row.BrandName,
		SeriesId:        row.SeriesID,
		SeriesName:      row.SeriesName,
		SaleType:        row.SaleType,
		ShippedQuantity: row.ShippedQuantity,
		CostAmountMinor: row.CostAmountMinor,
		CoverUrl:        row.CoverURL,
		SaleAmountMinor: extra.SaleAmountMinor,
	}
}

func adminProductDetailToProto(row *store.AdminProductRow) *catalog.AdminProductDetail {
	extra := row.Extra()
	detail := &catalog.AdminProductDetail{
		Product:       adminProductToProto(row),
		TotalStock:    extra.TotalStock,
		FrozenStock:   extra.FrozenStock,
		HalfBodyImage: extra.HalfBodyImage,
		ThumbUrl:      extra.ThumbURL,
		DetailIntro:   extra.DetailIntro,
		DetailImages:  extra.DetailImages,
	}
	for _, param := range extra.DetailParams {
		detail.DetailParams = append(detail.DetailParams, &catalog.ProductDetailParam{Name: param.Name, Value: param.Value})
	}
	return detail
}

func marshalAdminProductExtra(extra store.AdminProductExtra) string {
	if extra.DetailImages == nil {
		extra.DetailImages = []string{}
	}
	if extra.DetailParams == nil {
		extra.DetailParams = []store.AdminProductParam{}
	}
	raw, err := json.Marshal(extra)
	if err != nil {
		return "{}"
	}
	return string(raw)
}

func adminDetailParams(params []*catalog.ProductDetailParam) []store.AdminProductParam {
	out := make([]store.AdminProductParam, 0, len(params))
	for _, param := range params {
		if param == nil {
			continue
		}
		out = append(out, store.AdminProductParam{Name: param.Name, Value: param.Value})
	}
	return out
}
