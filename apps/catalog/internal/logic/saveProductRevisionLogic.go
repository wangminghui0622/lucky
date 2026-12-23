package logic

import (
	"context"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveProductRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveProductRevisionLogic {
	return &SaveProductRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func moneyValues(money *catalog.Money) (int64, string) {
	if money == nil {
		return 0, ""
	}
	return money.AmountMinor, money.Currency
}

// 保存修订：改标题/SKU 字段，草稿 blob，同参数幂等
func (l *SaveProductRevisionLogic) SaveProductRevision(in *catalog.SaveProductRevisionRequest) (*catalog.Product, error) {
	if in == nil || in.ProductId == 0 || in.ExpectedVersion == 0 {
		return nil, productInvalid("product_id and expected_version are required")
	}
	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > 255 || len(in.Skus) == 0 {
		return nil, productInvalid("title and skus are required")
	}
	tenant := currentTenant(l.ctx)
	current, err := l.svcCtx.Store.GetProduct(l.ctx, tenant, in.ProductId)
	if err != nil {
		return nil, mapProductError(err)
	}
	if current.Status != productStatusActive || current.Version != in.ExpectedVersion || len(current.SKUs) != len(in.Skus) {
		return nil, productConflict("product version or status conflict")
	}
	draft := cloneProduct(current)
	draft.Title = title
	draft.Version = current.Version + 1
	draft.Status = productStatusDraft
	index := make(map[uint64]int, len(draft.SKUs))
	for i := range draft.SKUs {
		index[draft.SKUs[i].ID] = i
	}
	seen := make(map[uint64]bool, len(in.Skus))
	for _, changed := range in.Skus {
		if changed == nil {
			return nil, productInvalid("sku revision is required")
		}
		i, ok := index[changed.SkuId]
		if !ok || changed.SkuId == 0 || seen[changed.SkuId] {
			return nil, productConflict("sku revision does not match current version")
		}
		seen[changed.SkuId] = true
		skuTitle := strings.TrimSpace(changed.Title)
		externalCode := strings.TrimSpace(changed.ExternalCode)
		saleAmount, saleCurrency := moneyValues(changed.SalePrice)
		referenceAmount, referenceCurrency := moneyValues(changed.ReferencePrice)
		if skuTitle == "" || len([]rune(skuTitle)) > 255 || len([]rune(externalCode)) > 128 ||
			!validFulfillment(changed.FulfillmentMode) || saleAmount < 0 || referenceAmount < 0 ||
			!validCurrency(saleCurrency) || saleCurrency != referenceCurrency {
			return nil, productInvalid("sku revision is invalid")
		}
		sku := &draft.SKUs[i]
		sku.Title = skuTitle
		sku.ExternalCode = externalCode
		sku.FulfillmentMode = int32(changed.FulfillmentMode)
		sku.SaleAmountMinor = saleAmount
		sku.ReferenceAmountMinor = referenceAmount
		sku.Currency = saleCurrency
		sku.Status = productStatusDraft
	}
	if len(seen) != len(draft.SKUs) {
		return nil, productConflict("sku revision does not match current version")
	}
	saved, err := l.svcCtx.Store.SaveRevisionDraft(l.ctx, tenant, current.ID, current.Version, draft)
	if err != nil {
		return nil, mapProductError(err)
	}
	return mapProduct(saved), nil
}
