package types

import (
	"encoding/json"
	"testing"
)

func TestCatalogFlexibleJSON(t *testing.T) {
	var req PublishProductReq
	if err := json.Unmarshal([]byte(`{"expectedVersion":"12"}`), &req); err != nil {
		t.Fatalf("string version: %v", err)
	}
	if req.ExpectedVersion.Int64() != 12 {
		t.Fatalf("version=%d", req.ExpectedVersion.Int64())
	}
	if err := json.Unmarshal([]byte(`{"expectedVersion":7}`), &req); err != nil {
		t.Fatalf("numeric version: %v", err)
	}
	if req.ExpectedVersion.Int64() != 7 {
		t.Fatalf("version=%d", req.ExpectedVersion.Int64())
	}
	var product CreateProductReq
	payload := `{
		"productCode":"P1","title":"T",
		"options":[{"name":"Color","sortOrder":0,"values":[{"value":"Red","sortOrder":0}]}],
		"skus":[{
			"skuCode":"S1","title":"Red","fulfillmentMode":"FULFILLMENT_MODE_PHYSICAL",
			"salePrice":{"amountMinor":"100","currency":"CNY"},
			"referencePrice":{"amountMinor":120,"currency":"CNY"},
			"selections":[{"optionIndex":0,"valueIndex":"0"}]
		}]
	}`
	if err := json.Unmarshal([]byte(payload), &product); err != nil {
		t.Fatalf("create product: %v", err)
	}
	if product.Skus[0].SalePrice.AmountMinor.Int64() != 100 ||
		product.Skus[0].ReferencePrice.AmountMinor.Int64() != 120 ||
		product.Skus[0].Selections[0].ValueIndex.Int64() != 0 ||
		product.Skus[0].FulfillmentMode.String() != "FULFILLMENT_MODE_PHYSICAL" {
		t.Fatalf("unexpected product: %+v", product)
	}
	var numeric CreateSKUReq
	if err := json.Unmarshal([]byte(`{"fulfillmentMode":2}`), &numeric); err != nil {
		t.Fatalf("numeric fulfillment: %v", err)
	}
	if numeric.FulfillmentMode.String() != "2" {
		t.Fatalf("fulfillment=%q", numeric.FulfillmentMode.String())
	}
}
