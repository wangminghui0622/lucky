package catalog

import (
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"
)

func parseFulfillmentMode(raw string) catalogpb.FulfillmentMode {
	switch strings.ToUpper(strings.TrimSpace(raw)) {
	case "1", "PHYSICAL", "FULFILLMENT_MODE_PHYSICAL":
		return catalogpb.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL
	case "2", "DIGITAL", "FULFILLMENT_MODE_DIGITAL":
		return catalogpb.FulfillmentMode_FULFILLMENT_MODE_DIGITAL
	case "3", "NONE", "FULFILLMENT_MODE_NONE":
		return catalogpb.FulfillmentMode_FULFILLMENT_MODE_NONE
	default:
		return catalogpb.FulfillmentMode_FULFILLMENT_MODE_UNSPECIFIED
	}
}

func productIDValue(id int64) uint64 {
	if id <= 0 {
		return 0
	}
	return uint64(id)
}

func productVersionValue(version types.FlexInt64) uint64 {
	if version.Int64() <= 0 {
		return 0
	}
	return uint64(version.Int64())
}

func createProductRequestToProto(req *types.CreateProductReq) *catalogpb.CreateProductRequest {
	if req == nil {
		return nil
	}
	out := &catalogpb.CreateProductRequest{
		ProductCode: req.ProductCode,
		Title:       req.Title,
		Options:     make([]*catalogpb.CreateProductOptionInput, 0, len(req.Options)),
		Skus:        make([]*catalogpb.CreateSKUInput, 0, len(req.Skus)),
	}
	for _, option := range req.Options {
		item := &catalogpb.CreateProductOptionInput{
			Name:      option.Name,
			SortOrder: int32(option.SortOrder),
			Values:    make([]*catalogpb.CreateOptionValueInput, 0, len(option.Values)),
		}
		for _, value := range option.Values {
			item.Values = append(item.Values, &catalogpb.CreateOptionValueInput{
				Value: value.Value, SortOrder: int32(value.SortOrder),
			})
		}
		out.Options = append(out.Options, item)
	}
	for _, sku := range req.Skus {
		item := &catalogpb.CreateSKUInput{
			SkuCode:         sku.SkuCode,
			Title:           sku.Title,
			FulfillmentMode: parseFulfillmentMode(sku.FulfillmentMode.String()),
			SalePrice:       &catalogpb.Money{AmountMinor: sku.SalePrice.AmountMinor.Int64(), Currency: sku.SalePrice.Currency},
			ReferencePrice:  &catalogpb.Money{AmountMinor: sku.ReferencePrice.AmountMinor.Int64(), Currency: sku.ReferencePrice.Currency},
			Selections:      make([]*catalogpb.CreateSKUSelectionInput, 0, len(sku.Selections)),
			ExternalCode:    sku.ExternalCode,
		}
		for _, selection := range sku.Selections {
			item.Selections = append(item.Selections, &catalogpb.CreateSKUSelectionInput{
				OptionIndex: int32(selection.OptionIndex.Int64()),
				ValueIndex:  int32(selection.ValueIndex.Int64()),
			})
		}
		out.Skus = append(out.Skus, item)
	}
	return out
}

func reviseSKUToProto(sku types.ReviseSKUReq) *catalogpb.ReviseSKUInput {
	return &catalogpb.ReviseSKUInput{
		SkuId:           productIDValue(sku.SkuId.Int64()),
		Title:           sku.Title,
		ExternalCode:    sku.ExternalCode,
		FulfillmentMode: parseFulfillmentMode(sku.FulfillmentMode.String()),
		SalePrice:       &catalogpb.Money{AmountMinor: sku.SalePrice.AmountMinor.Int64(), Currency: sku.SalePrice.Currency},
		ReferencePrice:  &catalogpb.Money{AmountMinor: sku.ReferencePrice.AmountMinor.Int64(), Currency: sku.ReferencePrice.Currency},
	}
}

func productToType(item *catalogpb.Product) *types.ProductResp {
	if item == nil {
		return &types.ProductResp{Options: []types.ProductOptionResp{}, Skus: []types.ProductSKUResp{}}
	}
	out := &types.ProductResp{
		ProductId:   strconv.FormatUint(item.ProductId, 10),
		ProductCode: item.ProductCode,
		Title:       item.Title,
		Status:      item.Status.String(),
		Options:     make([]types.ProductOptionResp, 0, len(item.Options)),
		Skus:        make([]types.ProductSKUResp, 0, len(item.Skus)),
		Version:     strconv.FormatUint(item.Version, 10),
	}
	for _, option := range item.Options {
		if option == nil {
			continue
		}
		po := types.ProductOptionResp{
			OptionId:  strconv.FormatUint(option.OptionId, 10),
			Name:      option.Name,
			SortOrder: option.SortOrder,
			Values:    make([]types.OptionValueResp, 0, len(option.Values)),
		}
		for _, value := range option.Values {
			if value == nil {
				continue
			}
			po.Values = append(po.Values, types.OptionValueResp{
				OptionValueId: strconv.FormatUint(value.OptionValueId, 10),
				OptionId:      strconv.FormatUint(value.OptionId, 10),
				Value:         value.Value,
				SortOrder:     value.SortOrder,
			})
		}
		out.Options = append(out.Options, po)
	}
	for _, sku := range item.Skus {
		if sku == nil {
			continue
		}
		ps := types.ProductSKUResp{
			SkuId:           strconv.FormatUint(sku.SkuId, 10),
			ProductId:       strconv.FormatUint(sku.ProductId, 10),
			SkuCode:         sku.SkuCode,
			Title:           sku.Title,
			Status:          sku.Status.String(),
			FulfillmentMode: sku.FulfillmentMode.String(),
			Selections:      make([]types.SKUSelectionResp, 0, len(sku.Selections)),
			ExternalCode:    sku.ExternalCode,
		}
		if sku.SalePrice != nil {
			ps.SalePrice = types.MoneyResp{
				AmountMinor: strconv.FormatInt(sku.SalePrice.AmountMinor, 10),
				Currency:    sku.SalePrice.Currency,
			}
		}
		if sku.ReferencePrice != nil {
			ps.ReferencePrice = types.MoneyResp{
				AmountMinor: strconv.FormatInt(sku.ReferencePrice.AmountMinor, 10),
				Currency:    sku.ReferencePrice.Currency,
			}
		}
		for _, selection := range sku.Selections {
			if selection == nil {
				continue
			}
			ps.Selections = append(ps.Selections, types.SKUSelectionResp{
				OptionId:      strconv.FormatUint(selection.OptionId, 10),
				OptionValueId: strconv.FormatUint(selection.OptionValueId, 10),
			})
		}
		out.Skus = append(out.Skus, ps)
	}
	return out
}
