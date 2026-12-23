package logic

import (
	"context"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveProductVariantRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveProductVariantRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveProductVariantRevisionLogic {
	return &SaveProductVariantRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 保存规格修订（删除/新增值/SKU，稳定 SKU 组合不可变）
func (l *SaveProductVariantRevisionLogic) SaveProductVariantRevision(in *catalog.SaveProductVariantRevisionRequest) (*catalog.Product, error) {
	if in == nil || in.ProductId == 0 || in.ExpectedVersion < 2 || in.Product == nil {
		return nil, productInvalid("product_id, expected_version and product are required")
	}
	tenant := currentTenant(l.ctx)
	current, err := l.svcCtx.Store.GetProduct(l.ctx, tenant, in.ProductId)
	if err != nil {
		return nil, mapProductError(err)
	}
	if current.Status != productStatusActive || current.Version != in.ExpectedVersion ||
		strings.TrimSpace(in.Product.ProductCode) != current.Code {
		return nil, productConflict("product version, status or code conflict")
	}
	draft, err := buildProductFromCreateRequest(in.Product, newCatalogAllocator(l.ctx, l.svcCtx))
	if err != nil {
		return nil, mapProductError(err)
	}
	if len(draft.Options) != len(current.Options) {
		return nil, productConflict("existing option dimensions must be preserved")
	}
	oldOptions := make(map[string]store.Option, len(current.Options))
	for _, option := range current.Options {
		oldOptions[option.Name] = option
	}
	optionIDs := make(map[uint64]uint64, len(draft.Options))
	valueIDs := make(map[uint64]uint64)
	for i := range draft.Options {
		option := &draft.Options[i]
		old, ok := oldOptions[option.Name]
		if !ok {
			return nil, productConflict("existing option dimensions must be preserved")
		}
		optionIDs[option.ID] = old.ID
		oldValues := make(map[string]uint64, len(old.Values))
		for _, value := range old.Values {
			oldValues[value.Value] = value.ID
		}
		for j := range option.Values {
			value := &option.Values[j]
			allocatedID := value.ID
			if oldID, exists := oldValues[value.Value]; exists {
				value.ID = oldID
			}
			valueIDs[allocatedID] = value.ID
			value.OptionID = old.ID
		}
		option.ID = old.ID
		option.ProductID = current.ID
	}
	oldSKUs := make(map[string]store.SKU, len(current.SKUs))
	for _, sku := range current.SKUs {
		oldSKUs[sku.Code] = sku
	}
	for i := range draft.SKUs {
		sku := &draft.SKUs[i]
		for j := range sku.Selections {
			selection := &sku.Selections[j]
			optionID, ok := optionIDs[selection.OptionID]
			if !ok {
				return nil, productConflict("sku selection references an unknown option")
			}
			valueID, ok := valueIDs[selection.OptionValueID]
			if !ok {
				return nil, productConflict("sku selection references an unknown option value")
			}
			selection.OptionID = optionID
			selection.OptionValueID = valueID
		}
		if old, exists := oldSKUs[sku.Code]; exists {
			if !sameSelections(old.Selections, sku.Selections) {
				return nil, productConflict("a stable sku cannot change its variant combination")
			}
			sku.ID = old.ID
		}
		sku.ProductID = current.ID
		sku.Status = productStatusDraft
	}
	draft.ID = current.ID
	draft.TenantID = current.TenantID
	draft.Code = current.Code
	draft.Version = current.Version + 1
	draft.Status = productStatusDraft
	draft.IPID = current.IPID
	draft.BrandID = current.BrandID
	draft.SeriesID = current.SeriesID
	draft.SaleType = current.SaleType
	if draft.SaleType == "" {
		draft.SaleType = "IN_STOCK"
	}
	draft.ShippedQuantity = current.ShippedQuantity
	draft.CostAmountMinor = current.CostAmountMinor
	draft.CoverURL = current.CoverURL
	draft.AdminJSON = current.AdminJSON
	if draft.AdminJSON == "" {
		draft.AdminJSON = "{}"
	}
	saved, err := l.svcCtx.Store.SaveRevisionDraft(l.ctx, tenant, current.ID, current.Version, draft)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(saved), nil
}
