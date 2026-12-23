package catalog

import (
	"testing"

	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"
)

func TestParseFulfillmentMode(t *testing.T) {
	cases := map[string]catalogpb.FulfillmentMode{
		"1":                         catalogpb.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL,
		"PHYSICAL":                  catalogpb.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL,
		"FULFILLMENT_MODE_PHYSICAL": catalogpb.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL,
		"2":                         catalogpb.FulfillmentMode_FULFILLMENT_MODE_DIGITAL,
		"FULFILLMENT_MODE_DIGITAL":  catalogpb.FulfillmentMode_FULFILLMENT_MODE_DIGITAL,
		"3":                         catalogpb.FulfillmentMode_FULFILLMENT_MODE_NONE,
		"FULFILLMENT_MODE_NONE":     catalogpb.FulfillmentMode_FULFILLMENT_MODE_NONE,
		"":                          catalogpb.FulfillmentMode_FULFILLMENT_MODE_UNSPECIFIED,
		"unknown":                   catalogpb.FulfillmentMode_FULFILLMENT_MODE_UNSPECIFIED,
	}
	for raw, want := range cases {
		if got := parseFulfillmentMode(raw); got != want {
			t.Fatalf("parseFulfillmentMode(%q)=%v want %v", raw, got, want)
		}
	}
}

func TestCreateProductRequestToProtoAndResponse(t *testing.T) {
	var sale, reference types.FlexInt64 = 100, 120
	var optionIndex, valueIndex types.FlexInt64 = 0, 0
	var skuID types.FlexInt64 = 301
	var expectedVersion types.FlexInt64 = 2
	req := &types.CreateProductReq{
		ProductCode: "P1", Title: "Product",
		Options: []types.CreateOptionReq{{
			Name: "Color", Values: []types.CreateValueReq{{Value: "Red"}},
		}},
		Skus: []types.CreateSKUReq{{
			SkuCode: "S1", Title: "Red", FulfillmentMode: "FULFILLMENT_MODE_PHYSICAL",
			SalePrice:      types.MoneyReq{AmountMinor: sale, Currency: "CNY"},
			ReferencePrice: types.MoneyReq{AmountMinor: reference, Currency: "CNY"},
			Selections:     []types.SelectionReq{{OptionIndex: optionIndex, ValueIndex: valueIndex}},
		}},
	}
	protoReq := createProductRequestToProto(req)
	if protoReq.ProductCode != "P1" || len(protoReq.Options) != 1 || len(protoReq.Skus) != 1 {
		t.Fatalf("unexpected proto request: %+v", protoReq)
	}
	if protoReq.Skus[0].FulfillmentMode != catalogpb.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL ||
		protoReq.Skus[0].SalePrice.AmountMinor != 100 || protoReq.Skus[0].ReferencePrice.AmountMinor != 120 {
		t.Fatalf("unexpected proto sku: %+v", protoReq.Skus[0])
	}
	proto := &catalogpb.Product{
		ProductId: 800000001, ProductCode: "P1", Title: "Product",
		Status: catalogpb.ProductStatus_PRODUCT_STATUS_ACTIVE, Version: 2,
		Options: []*catalogpb.ProductOption{{
			OptionId: 101, Name: "Color",
			Values: []*catalogpb.OptionValue{{OptionValueId: 201, OptionId: 101, Value: "Red"}},
		}},
		Skus: []*catalogpb.SKU{{
			SkuId: 301, ProductId: 800000001, SkuCode: "S1", Title: "Red",
			Status:          catalogpb.ProductStatus_PRODUCT_STATUS_ACTIVE,
			FulfillmentMode: catalogpb.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL,
			SalePrice:       &catalogpb.Money{AmountMinor: 100, Currency: "CNY"},
			ReferencePrice:  &catalogpb.Money{AmountMinor: 120, Currency: "CNY"},
			Selections:      []*catalogpb.SKUSelection{{OptionId: 101, OptionValueId: 201}},
		}},
	}
	resp := productToType(proto)
	if resp.ProductId != "800000001" || resp.Status != "PRODUCT_STATUS_ACTIVE" || resp.Version != "2" {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if len(resp.Skus) != 1 || resp.Skus[0].SalePrice.AmountMinor != "100" ||
		resp.Skus[0].FulfillmentMode != "FULFILLMENT_MODE_PHYSICAL" ||
		resp.Skus[0].Selections[0].OptionValueId != "201" {
		t.Fatalf("unexpected response sku: %+v", resp.Skus)
	}
	if productIDValue(-1) != 0 || productVersionValue(expectedVersion) != 2 {
		t.Fatal("unexpected id/version conversion")
	}
	if revise := reviseSKUToProto(types.ReviseSKUReq{
		SkuId: skuID, Title: "Red", FulfillmentMode: "PHYSICAL",
		SalePrice:      types.MoneyReq{AmountMinor: sale, Currency: "CNY"},
		ReferencePrice: types.MoneyReq{AmountMinor: reference, Currency: "CNY"},
	}); revise.SkuId != 301 || revise.FulfillmentMode != catalogpb.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL {
		t.Fatalf("unexpected revise sku: %+v", revise)
	}
}
