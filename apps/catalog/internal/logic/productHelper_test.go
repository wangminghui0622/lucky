package logic

import (
	"strings"
	"testing"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func testAllocator() func(kind string) (uint64, error) {
	next := map[string]uint64{"option": 100, "option_value": 200, "sku": 300}
	return func(kind string) (uint64, error) {
		next[kind]++
		return next[kind], nil
	}
}

func validCreateProductRequest() *catalog.CreateProductRequest {
	money := func(amount int64) *catalog.Money {
		return &catalog.Money{AmountMinor: amount, Currency: "CNY"}
	}
	return &catalog.CreateProductRequest{
		ProductCode: "FIGURE-001",
		Title:       "Figure",
		Options: []*catalog.CreateProductOptionInput{
			{Name: "Color", Values: []*catalog.CreateOptionValueInput{{Value: "Red"}, {Value: "Blue"}}},
			{Name: "Size", Values: []*catalog.CreateOptionValueInput{{Value: "M"}, {Value: "L"}}},
		},
		Skus: []*catalog.CreateSKUInput{
			{
				SkuCode: "FIG-R-M", Title: "Red/M", FulfillmentMode: catalog.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL,
				SalePrice: money(1000), ReferencePrice: money(1200),
				Selections: []*catalog.CreateSKUSelectionInput{{OptionIndex: 0, ValueIndex: 0}, {OptionIndex: 1, ValueIndex: 0}},
			},
			{
				SkuCode: "FIG-B-L", Title: "Blue/L", FulfillmentMode: catalog.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL,
				SalePrice: money(1000), ReferencePrice: money(1200),
				Selections: []*catalog.CreateSKUSelectionInput{{OptionIndex: 0, ValueIndex: 1}, {OptionIndex: 1, ValueIndex: 1}},
			},
		},
	}
}

func TestBuildProductFromCreateRequestValid(t *testing.T) {
	product, err := buildProductFromCreateRequest(validCreateProductRequest(), testAllocator())
	if err != nil {
		t.Fatalf("build valid product: %v", err)
	}
	if len(product.Options) != 2 || len(product.SKUs) != 2 {
		t.Fatalf("options=%d skus=%d", len(product.Options), len(product.SKUs))
	}
	if product.Status != productStatusDraft || product.Version != 1 || product.SaleType != "IN_STOCK" {
		t.Fatalf("unexpected product defaults: %+v", product)
	}
	for _, sku := range product.SKUs {
		if len(sku.Selections) != 2 {
			t.Fatalf("sku %s selections=%d", sku.Code, len(sku.Selections))
		}
	}
}

func TestBuildProductFromCreateRequestValidation(t *testing.T) {
	cases := []struct {
		name   string
		change func(*catalog.CreateProductRequest)
	}{
		{"empty code", func(r *catalog.CreateProductRequest) { r.ProductCode = "" }},
		{"empty title", func(r *catalog.CreateProductRequest) { r.Title = " " }},
		{"no skus", func(r *catalog.CreateProductRequest) { r.Skus = nil }},
		{"duplicate option", func(r *catalog.CreateProductRequest) { r.Options[1].Name = "Color" }},
		{"missing option values", func(r *catalog.CreateProductRequest) { r.Options[0].Values = nil }},
		{"duplicate sku code", func(r *catalog.CreateProductRequest) { r.Skus[1].SkuCode = r.Skus[0].SkuCode }},
		{"unspecified fulfillment", func(r *catalog.CreateProductRequest) {
			r.Skus[0].FulfillmentMode = catalog.FulfillmentMode_FULFILLMENT_MODE_UNSPECIFIED
		}},
		{"negative sale price", func(r *catalog.CreateProductRequest) { r.Skus[0].SalePrice.AmountMinor = -1 }},
		{"currency mismatch", func(r *catalog.CreateProductRequest) { r.Skus[0].ReferencePrice.Currency = "USD" }},
		{"invalid currency", func(r *catalog.CreateProductRequest) {
			r.Skus[0].SalePrice.Currency = "cny"
			r.Skus[0].ReferencePrice.Currency = "cny"
		}},
		{"missing selection option", func(r *catalog.CreateProductRequest) {
			r.Skus[0].Selections = r.Skus[0].Selections[:1]
		}},
		{"invalid selection option", func(r *catalog.CreateProductRequest) {
			r.Skus[0].Selections[0].OptionIndex = 9
		}},
		{"duplicate option selection", func(r *catalog.CreateProductRequest) {
			r.Skus[0].Selections[1].OptionIndex = 0
		}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := validCreateProductRequest()
			tc.change(req)
			if _, err := buildProductFromCreateRequest(req, testAllocator()); err == nil {
				t.Fatal("expected validation error")
			}
		})
	}
}

func TestBuildProductRejectsDuplicateCombinationRegardlessOfOrder(t *testing.T) {
	req := validCreateProductRequest()
	req.Skus[1].Selections = []*catalog.CreateSKUSelectionInput{
		{OptionIndex: 1, ValueIndex: 0}, {OptionIndex: 0, ValueIndex: 0},
	}
	_, err := buildProductFromCreateRequest(req, testAllocator())
	if status.Code(err) != codes.InvalidArgument {
		t.Fatalf("expected invalid combination, got %v", err)
	}
	if !strings.Contains(err.Error(), "combination") {
		t.Fatalf("unexpected error: %v", err)
	}
}

func TestMapProductProto(t *testing.T) {
	product := &store.Product{
		ID: 10, Code: "FIGURE-001", Title: "Figure", Status: productStatusActive, Version: 2,
		Options: []store.Option{{
			ID: 101, Name: "Color", SortOrder: 1,
			Values: []store.OptionValue{{ID: 201, OptionID: 101, Value: "Red", SortOrder: 1}},
		}},
		SKUs: []store.SKU{{
			ID: 301, ProductID: 10, Code: "FIG-R", Title: "Red",
			Status: productStatusActive, FulfillmentMode: int32(catalog.FulfillmentMode_FULFILLMENT_MODE_PHYSICAL),
			SaleAmountMinor: 1000, ReferenceAmountMinor: 1200, Currency: "CNY",
			Selections: []store.SKUSelection{{OptionID: 101, OptionValueID: 201}},
		}},
	}
	out := mapProduct(product)
	if out.ProductId != 10 || out.Status != catalog.ProductStatus_PRODUCT_STATUS_ACTIVE || out.Version != 2 {
		t.Fatalf("unexpected proto product: %+v", out)
	}
	if len(out.Options) != 1 || len(out.Options[0].Values) != 1 || out.Options[0].Values[0].OptionValueId != 201 {
		t.Fatalf("unexpected options: %+v", out.Options)
	}
	if len(out.Skus) != 1 || out.Skus[0].SkuId != 301 || out.Skus[0].SalePrice.AmountMinor != 1000 {
		t.Fatalf("unexpected skus: %+v", out.Skus)
	}
	if len(out.Skus[0].Selections) != 1 || out.Skus[0].Selections[0].OptionId != 101 {
		t.Fatalf("unexpected selections: %+v", out.Skus[0].Selections)
	}
}
