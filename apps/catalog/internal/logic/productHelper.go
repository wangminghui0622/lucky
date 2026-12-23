package logic

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func productInvalid(message string) error {
	return status.Error(codes.InvalidArgument, message)
}

func productConflict(message string) error {
	return status.Error(codes.FailedPrecondition, message)
}

func validFulfillment(mode catalog.FulfillmentMode) bool {
	return mode == catalog.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL ||
		mode == catalog.FulfillmentMode_FULFILLMENT_MODE_DIGITAL ||
		mode == catalog.FulfillmentMode_FULFILLMENT_MODE_NONE
}

func validFulfillmentInt(mode int32) bool {
	return mode == 1 || mode == 2 || mode == 3
}

func validCurrency(currency string) bool {
	if len(currency) != 3 {
		return false
	}
	for _, r := range currency {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

func buildProductFromCreateRequest(req *catalog.CreateProductRequest, alloc func(kind string) (uint64, error)) (*store.Product, error) {
	if req == nil {
		return nil, productInvalid("request is required")
	}
	code := strings.TrimSpace(req.ProductCode)
	title := strings.TrimSpace(req.Title)
	if code == "" || len([]rune(code)) > 64 {
		return nil, productInvalid("product code is required and must be at most 64 characters")
	}
	if title == "" || len([]rune(title)) > 255 {
		return nil, productInvalid("product title is required and must be at most 255 characters")
	}
	product := &store.Product{
		Code: code, Title: title, Status: productStatusDraft, Version: 1,
		SaleType: "IN_STOCK", AdminJSON: "{}", Options: []store.Option{}, SKUs: []store.SKU{},
	}
	optionNames := make(map[string]bool, len(req.Options))
	for _, optionInput := range req.Options {
		if optionInput == nil {
			return nil, productInvalid("option is required")
		}
		name := strings.TrimSpace(optionInput.Name)
		if name == "" || len([]rune(name)) > 64 || optionNames[name] {
			return nil, productInvalid(fmt.Sprintf("invalid or duplicate option %q", name))
		}
		optionNames[name] = true
		if len(optionInput.Values) == 0 {
			return nil, productInvalid(fmt.Sprintf("option %q requires values", name))
		}
		optionID, err := alloc("option")
		if err != nil {
			return nil, err
		}
		option := store.Option{ID: optionID, Name: name, SortOrder: optionInput.SortOrder, Values: []store.OptionValue{}}
		valueNames := make(map[string]bool, len(optionInput.Values))
		for _, valueInput := range optionInput.Values {
			if valueInput == nil {
				return nil, productInvalid(fmt.Sprintf("option %q has an empty value", name))
			}
			value := strings.TrimSpace(valueInput.Value)
			if value == "" || len([]rune(value)) > 128 || valueNames[value] {
				return nil, productInvalid(fmt.Sprintf("invalid or duplicate value %q for option %q", value, name))
			}
			valueNames[value] = true
			valueID, err := alloc("option_value")
			if err != nil {
				return nil, err
			}
			option.Values = append(option.Values, store.OptionValue{
				ID: valueID, OptionID: option.ID, Value: value, SortOrder: valueInput.SortOrder,
			})
		}
		product.Options = append(product.Options, option)
	}
	if len(req.Skus) == 0 {
		return nil, productInvalid("at least one sku is required")
	}
	skuCodes := make(map[string]bool, len(req.Skus))
	combinations := make(map[string]bool, len(req.Skus))
	for _, skuInput := range req.Skus {
		if skuInput == nil {
			return nil, productInvalid("sku is required")
		}
		skuCode := strings.TrimSpace(skuInput.SkuCode)
		skuTitle := strings.TrimSpace(skuInput.Title)
		if skuCode == "" || len([]rune(skuCode)) > 64 || skuCodes[skuCode] {
			return nil, productInvalid(fmt.Sprintf("invalid or duplicate sku code %q", skuCode))
		}
		if skuTitle == "" || len([]rune(skuTitle)) > 255 {
			return nil, productInvalid(fmt.Sprintf("sku %q title is required", skuCode))
		}
		skuCodes[skuCode] = true
		if !validFulfillment(skuInput.FulfillmentMode) {
			return nil, productInvalid(fmt.Sprintf("sku %q fulfillment mode is required", skuCode))
		}
		saleAmount, saleCurrency := int64(0), ""
		if skuInput.SalePrice != nil {
			saleAmount, saleCurrency = skuInput.SalePrice.AmountMinor, skuInput.SalePrice.Currency
		}
		referenceAmount, referenceCurrency := int64(0), ""
		if skuInput.ReferencePrice != nil {
			referenceAmount, referenceCurrency = skuInput.ReferencePrice.AmountMinor, skuInput.ReferencePrice.Currency
		}
		if saleAmount < 0 || referenceAmount < 0 || !validCurrency(saleCurrency) ||
			saleCurrency != referenceCurrency {
			return nil, productInvalid(fmt.Sprintf("sku %q price or currency is invalid", skuCode))
		}
		externalCode := strings.TrimSpace(skuInput.ExternalCode)
		if len([]rune(externalCode)) > 128 {
			return nil, productInvalid(fmt.Sprintf("sku %q external code is too long", skuCode))
		}
		if len(skuInput.Selections) != len(product.Options) {
			return nil, productInvalid(fmt.Sprintf("sku %q must select one value for every option", skuCode))
		}
		seen := make([]bool, len(product.Options))
		selectedValues := make([]uint64, len(product.Options))
		selections := make([]store.SKUSelection, 0, len(skuInput.Selections))
		for _, selection := range skuInput.Selections {
			if selection == nil {
				return nil, productInvalid(fmt.Sprintf("sku %q has invalid option selection", skuCode))
			}
			optionIndex := int(selection.OptionIndex)
			valueIndex := int(selection.ValueIndex)
			if optionIndex < 0 || optionIndex >= len(product.Options) || seen[optionIndex] {
				return nil, productInvalid(fmt.Sprintf("sku %q has invalid option selection", skuCode))
			}
			option := product.Options[optionIndex]
			if valueIndex < 0 || valueIndex >= len(option.Values) {
				return nil, productInvalid(fmt.Sprintf("sku %q has invalid value selection", skuCode))
			}
			seen[optionIndex] = true
			value := option.Values[valueIndex]
			selectedValues[optionIndex] = value.ID
			selections = append(selections, store.SKUSelection{OptionID: option.ID, OptionValueID: value.ID})
		}
		combo := ""
		for optionIndex, option := range product.Options {
			combo += fmt.Sprintf("%d:%d;", option.ID, selectedValues[optionIndex])
		}
		if combinations[combo] {
			return nil, productInvalid("duplicate sku option combination")
		}
		combinations[combo] = true
		skuID, err := alloc("sku")
		if err != nil {
			return nil, err
		}
		product.SKUs = append(product.SKUs, store.SKU{
			ID: skuID, Code: skuCode, Title: skuTitle, Status: productStatusDraft,
			FulfillmentMode: int32(skuInput.FulfillmentMode), SaleAmountMinor: saleAmount,
			ReferenceAmountMinor: referenceAmount, Currency: saleCurrency,
			ExternalCode: externalCode, Selections: selections,
		})
	}
	return product, nil
}

func cloneProduct(p *store.Product) *store.Product {
	if p == nil {
		return nil
	}
	copied := *p
	copied.Options = make([]store.Option, len(p.Options))
	for i, option := range p.Options {
		copied.Options[i] = option
		copied.Options[i].Values = append([]store.OptionValue(nil), option.Values...)
	}
	copied.SKUs = make([]store.SKU, len(p.SKUs))
	for i, sku := range p.SKUs {
		copied.SKUs[i] = sku
		copied.SKUs[i].Selections = append([]store.SKUSelection(nil), sku.Selections...)
	}
	return &copied
}

func sameSelections(a, b []store.SKUSelection) bool {
	if len(a) != len(b) {
		return false
	}
	byOption := make(map[uint64]uint64, len(a))
	for _, selection := range a {
		byOption[selection.OptionID] = selection.OptionValueID
	}
	for _, selection := range b {
		if byOption[selection.OptionID] != selection.OptionValueID {
			return false
		}
	}
	return true
}

func mapProductError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, store.ErrConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, store.ErrDuplicate):
		return status.Error(codes.AlreadyExists, err.Error())
	case errors.Is(err, store.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func mapProduct(p *store.Product) *catalog.Product {
	if p == nil {
		return nil
	}
	out := &catalog.Product{
		ProductId: p.ID, ProductCode: p.Code, Title: p.Title,
		Status: catalog.ProductStatus(p.Status), Version: p.Version,
		Options: make([]*catalog.ProductOption, 0, len(p.Options)),
		Skus:    make([]*catalog.SKU, 0, len(p.SKUs)),
	}
	for _, option := range p.Options {
		po := &catalog.ProductOption{
			OptionId: option.ID, Name: option.Name, SortOrder: option.SortOrder,
			Values: make([]*catalog.OptionValue, 0, len(option.Values)),
		}
		for _, value := range option.Values {
			po.Values = append(po.Values, &catalog.OptionValue{
				OptionValueId: value.ID, OptionId: option.ID, Value: value.Value, SortOrder: value.SortOrder,
			})
		}
		out.Options = append(out.Options, po)
	}
	for i := range p.SKUs {
		sku := &p.SKUs[i]
		productID := sku.ProductID
		if productID == 0 {
			productID = p.ID
		}
		ps := &catalog.SKU{
			SkuId: sku.ID, ProductId: productID, SkuCode: sku.Code, Title: sku.Title,
			Status:          catalog.ProductStatus(sku.Status),
			FulfillmentMode: catalog.FulfillmentMode(sku.FulfillmentMode),
			SalePrice:       &catalog.Money{AmountMinor: sku.SaleAmountMinor, Currency: sku.Currency},
			ReferencePrice:  &catalog.Money{AmountMinor: sku.ReferenceAmountMinor, Currency: sku.Currency},
			ExternalCode:    sku.ExternalCode,
			Selections:      make([]*catalog.SKUSelection, 0, len(sku.Selections)),
		}
		for _, selection := range sku.Selections {
			ps.Selections = append(ps.Selections, &catalog.SKUSelection{
				OptionId: selection.OptionID, OptionValueId: selection.OptionValueID,
			})
		}
		out.Skus = append(out.Skus, ps)
	}
	return out
}

func mapSKU(sku *store.SKU) *catalog.SKU {
	if sku == nil {
		return nil
	}
	out := &catalog.SKU{
		SkuId: sku.ID, ProductId: sku.ProductID, SkuCode: sku.Code, Title: sku.Title,
		Status: catalog.ProductStatus(sku.Status), FulfillmentMode: catalog.FulfillmentMode(sku.FulfillmentMode),
		SalePrice:      &catalog.Money{AmountMinor: sku.SaleAmountMinor, Currency: sku.Currency},
		ReferencePrice: &catalog.Money{AmountMinor: sku.ReferenceAmountMinor, Currency: sku.Currency},
		ExternalCode:   sku.ExternalCode,
		Selections:     make([]*catalog.SKUSelection, 0, len(sku.Selections)),
	}
	for _, selection := range sku.Selections {
		out.Selections = append(out.Selections, &catalog.SKUSelection{
			OptionId: selection.OptionID, OptionValueId: selection.OptionValueID,
		})
	}
	return out
}

func newCatalogAllocator(ctx context.Context, svcCtx *svc.ServiceContext) func(kind string) (uint64, error) {
	return func(kind string) (uint64, error) {
		return svcCtx.Store.NextCatalogID(ctx, kind)
	}
}
