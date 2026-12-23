package store

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"time"

	"gorm.io/gorm"
)

var (
	ErrConflict = errors.New("catalog conflict")
	ErrInvalid  = errors.New("catalog invalid")
)

type OptionValue struct {
	ID        uint64 `gorm:"column:id" json:"id"`
	OptionID  uint64 `gorm:"column:option_id" json:"optionId"`
	Value     string `gorm:"column:value" json:"value"`
	SortOrder int32  `gorm:"column:sort_order" json:"sortOrder"`
}

type Option struct {
	ID        uint64        `gorm:"column:id" json:"id"`
	ProductID uint64        `gorm:"column:product_id" json:"productId"`
	Name      string        `gorm:"column:name" json:"name"`
	SortOrder int32         `gorm:"column:sort_order" json:"sortOrder"`
	Values    []OptionValue `gorm:"-" json:"values"`
}

type SKUSelection struct {
	SKUID         uint64 `gorm:"column:sku_id" json:"skuId"`
	OptionID      uint64 `gorm:"column:option_id" json:"optionId"`
	OptionValueID uint64 `gorm:"column:option_value_id" json:"optionValueId"`
}

type SKU struct {
	ID                   uint64         `gorm:"column:id" json:"id"`
	ProductID            uint64         `gorm:"column:product_id" json:"productId"`
	Code                 string         `gorm:"column:sku_code" json:"code"`
	Title                string         `gorm:"column:title" json:"title"`
	Status               int32          `gorm:"column:status" json:"status"`
	FulfillmentMode      int32          `gorm:"column:fulfillment_mode" json:"fulfillmentMode"`
	SaleAmountMinor      int64          `gorm:"column:sale_amount_minor" json:"saleAmountMinor"`
	ReferenceAmountMinor int64          `gorm:"column:reference_amount_minor" json:"referenceAmountMinor"`
	Currency             string         `gorm:"column:currency" json:"currency"`
	ExternalCode         string         `gorm:"column:external_code" json:"externalCode"`
	Selections           []SKUSelection `gorm:"-" json:"selections"`
}

type Product struct {
	ID              uint64   `gorm:"column:id" json:"id"`
	TenantID        int64    `gorm:"column:tenant_id" json:"tenantId"`
	Code            string   `gorm:"column:product_code" json:"code"`
	Title           string   `gorm:"column:title" json:"title"`
	Status          int32    `gorm:"column:status" json:"status"`
	Version         uint64   `gorm:"column:version" json:"version"`
	IPID            uint64   `gorm:"column:ip_id" json:"ipId"`
	BrandID         uint64   `gorm:"column:brand_id" json:"brandId"`
	SeriesID        uint64   `gorm:"column:series_id" json:"seriesId"`
	SaleType        string   `gorm:"column:sale_type" json:"saleType"`
	ShippedQuantity uint64   `gorm:"column:shipped_quantity" json:"shippedQuantity"`
	CostAmountMinor int64    `gorm:"column:cost_amount_minor" json:"costAmountMinor"`
	CoverURL        string   `gorm:"column:cover_url" json:"coverUrl"`
	AdminJSON       string   `gorm:"column:admin_json" json:"adminJson"`
	Options         []Option `gorm:"-" json:"options"`
	SKUs            []SKU    `gorm:"-" json:"skus"`
}

type ProductSummary struct {
	ID      uint64 `gorm:"column:id"`
	Code    string `gorm:"column:product_code"`
	Title   string `gorm:"column:title"`
	Status  int32  `gorm:"column:status"`
	Version uint64 `gorm:"column:version"`
}

type productHead struct {
	ID              uint64 `gorm:"column:id"`
	TenantID        int64  `gorm:"column:tenant_id"`
	Code            string `gorm:"column:product_code"`
	Title           string `gorm:"column:title"`
	Status          int32  `gorm:"column:status"`
	Version         uint64 `gorm:"column:version"`
	IPID            uint64 `gorm:"column:ip_id"`
	BrandID         uint64 `gorm:"column:brand_id"`
	SeriesID        uint64 `gorm:"column:series_id"`
	SaleType        string `gorm:"column:sale_type"`
	ShippedQuantity uint64 `gorm:"column:shipped_quantity"`
	CostAmountMinor int64  `gorm:"column:cost_amount_minor"`
	CoverURL        string `gorm:"column:cover_url"`
	AdminJSON       string `gorm:"column:admin_json"`
}

func (h *productHead) product() *Product {
	return &Product{
		ID: h.ID, TenantID: h.TenantID, Code: h.Code, Title: h.Title, Status: h.Status,
		Version: h.Version, IPID: h.IPID, BrandID: h.BrandID, SeriesID: h.SeriesID,
		SaleType: h.SaleType, ShippedQuantity: h.ShippedQuantity,
		CostAmountMinor: h.CostAmountMinor, CoverURL: h.CoverURL, AdminJSON: h.AdminJSON,
		Options: []Option{}, SKUs: []SKU{},
	}
}

func nextSequenceID(tx *gorm.DB, kind string) (uint64, error) {
	var next uint64
	if err := tx.Raw(`SELECT next_id FROM catalog_id_sequence WHERE name = ? FOR UPDATE`, kind).Scan(&next).Error; err != nil {
		return 0, err
	}
	if next == 0 {
		return 0, fmt.Errorf("catalog sequence %q is not initialized", kind)
	}
	if err := tx.Exec(`UPDATE catalog_id_sequence SET next_id = ? WHERE name = ?`, next+1, kind).Error; err != nil {
		return 0, err
	}
	return next, nil
}

// NextCatalogID allocates one ID from catalog_id_sequence. It is used when
// building revision drafts because new option values/SKUs need stable IDs
// before the draft is published.
func (s *Store) NextCatalogID(ctx context.Context, kind string) (uint64, error) {
	var id uint64
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var err error
		id, err = nextSequenceID(tx, kind)
		return err
	})
	return id, err
}

func loadLiveProduct(q *gorm.DB, ctx context.Context, tenantID, id uint64) (*Product, error) {
	var head productHead
	if err := q.WithContext(ctx).Raw(`SELECT id, tenant_id, product_code, title, status, version,
		ip_id, brand_id, series_id, sale_type, shipped_quantity, cost_amount_minor, cover_url, admin_json
		FROM products WHERE tenant_id = ? AND id = ? LIMIT 1`, tenantID, id).Scan(&head).Error; err != nil {
		return nil, err
	}
	if head.ID == 0 {
		return nil, ErrNotFound
	}
	product := head.product()

	var options []Option
	if err := q.WithContext(ctx).Raw(`SELECT id, product_id, name, sort_order
		FROM product_options WHERE tenant_id = ? AND product_id = ?
		ORDER BY sort_order ASC, id ASC`, tenantID, id).Scan(&options).Error; err != nil {
		return nil, err
	}
	optionIndex := make(map[uint64]int, len(options))
	for i := range options {
		options[i].Values = []OptionValue{}
		optionIndex[options[i].ID] = i
	}
	if len(options) > 0 {
		optionIDs := make([]uint64, 0, len(options))
		for i := range options {
			optionIDs = append(optionIDs, options[i].ID)
		}
		var values []OptionValue
		if err := q.WithContext(ctx).Raw(`SELECT id, option_id, value, sort_order
			FROM option_values WHERE tenant_id = ? AND option_id IN ?
			ORDER BY option_id ASC, sort_order ASC, id ASC`, tenantID, optionIDs).Scan(&values).Error; err != nil {
			return nil, err
		}
		for _, value := range values {
			if idx, ok := optionIndex[value.OptionID]; ok {
				options[idx].Values = append(options[idx].Values, value)
			}
		}
	}
	product.Options = options

	var skus []SKU
	if err := q.WithContext(ctx).Raw(`SELECT id, product_id, sku_code, title, status, fulfillment_mode,
		sale_amount_minor, reference_amount_minor, currency, external_code
		FROM skus WHERE tenant_id = ? AND product_id = ? ORDER BY id ASC`, tenantID, id).Scan(&skus).Error; err != nil {
		return nil, err
	}
	skuIndex := make(map[uint64]int, len(skus))
	for i := range skus {
		skus[i].Selections = []SKUSelection{}
		skuIndex[skus[i].ID] = i
	}
	if len(skus) > 0 {
		var selections []SKUSelection
		if err := q.WithContext(ctx).Raw(`SELECT s.sku_id, s.option_id, s.option_value_id
			FROM sku_selections AS s
			JOIN skus AS k ON k.id = s.sku_id AND k.tenant_id = s.tenant_id
			WHERE s.tenant_id = ? AND k.product_id = ?
			ORDER BY s.sku_id ASC, s.option_id ASC`, tenantID, id).Scan(&selections).Error; err != nil {
			return nil, err
		}
		for _, selection := range selections {
			if idx, ok := skuIndex[selection.SKUID]; ok {
				skus[idx].Selections = append(skus[idx].Selections, selection)
			}
		}
	}
	product.SKUs = skus
	return product, nil
}

func loadSnapshot(q *gorm.DB, ctx context.Context, tenantID, id, version uint64) (*Product, error) {
	var row struct {
		SnapshotJSON []byte `gorm:"column:snapshot_json"`
	}
	if err := q.WithContext(ctx).Raw(`SELECT snapshot_json FROM product_published_snapshots
		WHERE tenant_id = ? AND product_id = ? AND version = ? LIMIT 1`, tenantID, id, version).Scan(&row).Error; err != nil {
		return nil, err
	}
	if len(row.SnapshotJSON) == 0 {
		return nil, ErrNotFound
	}
	var product Product
	if err := json.Unmarshal(row.SnapshotJSON, &product); err != nil {
		return nil, err
	}
	if product.Options == nil {
		product.Options = []Option{}
	}
	if product.SKUs == nil {
		product.SKUs = []SKU{}
	}
	return &product, nil
}

func (s *Store) SaveProduct(ctx context.Context, p *Product) (*Product, error) {
	if p == nil || p.TenantID <= 0 {
		return nil, ErrInvalid
	}
	var saved *Product
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if p.ID == 0 {
			id, err := nextSequenceID(tx, "product")
			if err != nil {
				return err
			}
			p.ID = id
		}
		now := time.Now().UTC()
		saleType := p.SaleType
		if saleType == "" {
			saleType = "IN_STOCK"
		}
		adminJSON := p.AdminJSON
		if adminJSON == "" {
			adminJSON = "{}"
		}
		if err := tx.Exec(`INSERT INTO products
			(id, product_code, title, status, version, ip_id, brand_id, series_id, sale_type,
			 shipped_quantity, cost_amount_minor, cover_url, admin_json, created_at, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			p.ID, p.Code, p.Title, p.Status, p.Version, p.IPID, p.BrandID, p.SeriesID, saleType,
			p.ShippedQuantity, p.CostAmountMinor, p.CoverURL, adminJSON, now, now, p.TenantID).Error; err != nil {
			if isDuplicate(err) {
				return ErrDuplicate
			}
			return err
		}
		for i := range p.Options {
			option := &p.Options[i]
			if option.ID == 0 {
				id, err := nextSequenceID(tx, "option")
				if err != nil {
					return err
				}
				option.ID = id
			}
			option.ProductID = p.ID
			if err := tx.Exec(`INSERT INTO product_options (id, product_id, name, sort_order, tenant_id)
				VALUES (?, ?, ?, ?, ?)`, option.ID, p.ID, option.Name, option.SortOrder, p.TenantID).Error; err != nil {
				if isDuplicate(err) {
					return ErrDuplicate
				}
				return err
			}
			for j := range option.Values {
				value := &option.Values[j]
				if value.ID == 0 {
					id, err := nextSequenceID(tx, "option_value")
					if err != nil {
						return err
					}
					value.ID = id
				}
				value.OptionID = option.ID
				if err := tx.Exec(`INSERT INTO option_values (id, option_id, value, sort_order, tenant_id)
					VALUES (?, ?, ?, ?, ?)`, value.ID, option.ID, value.Value, value.SortOrder, p.TenantID).Error; err != nil {
					if isDuplicate(err) {
						return ErrDuplicate
					}
					return err
				}
			}
		}
		for i := range p.SKUs {
			sku := &p.SKUs[i]
			if sku.ID == 0 {
				id, err := nextSequenceID(tx, "sku")
				if err != nil {
					return err
				}
				sku.ID = id
			}
			sku.ProductID = p.ID
			if err := tx.Exec(`INSERT INTO skus
				(id, product_id, sku_code, title, status, fulfillment_mode, sale_amount_minor,
				 reference_amount_minor, currency, external_code, version, created_at, updated_at, tenant_id)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				sku.ID, p.ID, sku.Code, sku.Title, sku.Status, sku.FulfillmentMode, sku.SaleAmountMinor,
				sku.ReferenceAmountMinor, sku.Currency, sku.ExternalCode, 1, now, now, p.TenantID).Error; err != nil {
				if isDuplicate(err) {
					return ErrDuplicate
				}
				return err
			}
			for j := range sku.Selections {
				selection := &sku.Selections[j]
				selection.SKUID = sku.ID
				if err := tx.Exec(`INSERT INTO sku_selections (sku_id, option_id, option_value_id, tenant_id)
					VALUES (?, ?, ?, ?)`, sku.ID, selection.OptionID, selection.OptionValueID, p.TenantID).Error; err != nil {
					if isDuplicate(err) {
						return ErrDuplicate
					}
					return err
				}
			}
		}
		loaded, err := loadLiveProduct(tx, ctx, uint64(p.TenantID), p.ID)
		if err != nil {
			return err
		}
		saved = loaded
		return nil
	})
	if err != nil {
		return nil, err
	}
	return saved, nil
}

func (s *Store) GetProduct(ctx context.Context, tenantID, id uint64) (*Product, error) {
	var head struct {
		ID      uint64 `gorm:"column:id"`
		Status  int32  `gorm:"column:status"`
		Version uint64 `gorm:"column:version"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT id, status, version FROM products
		WHERE tenant_id = ? AND id = ? LIMIT 1`, tenantID, id).Scan(&head).Error; err != nil {
		return nil, err
	}
	if head.ID == 0 {
		return nil, ErrNotFound
	}
	if head.Status == 2 {
		return loadSnapshot(s.db, ctx, tenantID, id, head.Version)
	}
	return loadLiveProduct(s.db, ctx, tenantID, id)
}

func (s *Store) GetPublishedProduct(ctx context.Context, tenantID, id, version uint64) (*Product, error) {
	return loadSnapshot(s.db, ctx, tenantID, id, version)
}

func (s *Store) ListProducts(ctx context.Context, tenantID, afterID uint64, limit uint32) ([]ProductSummary, error) {
	var rows []ProductSummary
	if err := s.db.WithContext(ctx).Raw(`SELECT id, product_code, title, status, version
		FROM products WHERE tenant_id = ? AND id > ? ORDER BY id ASC LIMIT ?`,
		tenantID, afterID, limit).Scan(&rows).Error; err != nil {
		return nil, err
	}
	if rows == nil {
		rows = []ProductSummary{}
	}
	return rows, nil
}

func (s *Store) GetSKU(ctx context.Context, tenantID, skuID uint64) (*SKU, error) {
	var sku SKU
	if err := s.db.WithContext(ctx).Raw(`SELECT id, product_id, sku_code, title, status, fulfillment_mode,
		sale_amount_minor, reference_amount_minor, currency, external_code
		FROM skus WHERE tenant_id = ? AND id = ? LIMIT 1`, tenantID, skuID).Scan(&sku).Error; err != nil {
		return nil, err
	}
	if sku.ID == 0 {
		return nil, ErrNotFound
	}
	sku.Selections = []SKUSelection{}
	if err := s.db.WithContext(ctx).Raw(`SELECT sku_id, option_id, option_value_id
		FROM sku_selections WHERE tenant_id = ? AND sku_id = ?
		ORDER BY option_id ASC`, tenantID, skuID).Scan(&sku.Selections).Error; err != nil {
		return nil, err
	}
	return &sku, nil
}

func lockProductForPublish(tx *gorm.DB, ctx context.Context, tenantID, id uint64) (*productHead, error) {
	var row struct {
		ID      uint64 `gorm:"column:id"`
		Status  int32  `gorm:"column:status"`
		Version uint64 `gorm:"column:version"`
	}
	if err := tx.WithContext(ctx).Raw(`SELECT id, status, version FROM products
		WHERE tenant_id = ? AND id = ? FOR UPDATE`, tenantID, id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, ErrNotFound
	}
	return &productHead{ID: row.ID, Status: row.Status, Version: row.Version}, nil
}

func (s *Store) PublishProduct(ctx context.Context, tenantID, id, expectedVersion uint64) (*Product, error) {
	var result *Product
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		head, err := lockProductForPublish(tx, ctx, tenantID, id)
		if err != nil {
			return err
		}
		if head.Status == 2 && expectedVersion < ^uint64(0) && head.Version == expectedVersion+1 {
			snapshot, err := loadSnapshot(tx, ctx, tenantID, id, head.Version)
			if err != nil {
				return err
			}
			result = snapshot
			return nil
		}
		if head.Status != 1 || head.Version != expectedVersion {
			return ErrConflict
		}
		var skuCount int64
		if err := tx.Raw(`SELECT COUNT(*) FROM skus WHERE tenant_id = ? AND product_id = ?`,
			tenantID, id).Scan(&skuCount).Error; err != nil {
			return err
		}
		if skuCount == 0 {
			return ErrConflict
		}
		now := time.Now().UTC()
		activated := tx.Exec(`UPDATE skus SET status = 2, version = version + 1, updated_at = ?
			WHERE tenant_id = ? AND product_id = ? AND status = 1`, now, tenantID, id)
		if activated.Error != nil {
			return activated.Error
		}
		if activated.RowsAffected != skuCount {
			return ErrConflict
		}
		updated := tx.Exec(`UPDATE products SET status = 2, version = version + 1, updated_at = ?
			WHERE tenant_id = ? AND id = ? AND status = 1 AND version = ?`, now, tenantID, id, expectedVersion)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrConflict
		}
		snapshot, err := loadLiveProduct(tx, ctx, tenantID, id)
		if err != nil {
			return err
		}
		snapshot.Status = 2
		snapshot.Version = expectedVersion + 1
		blob, err := json.Marshal(snapshot)
		if err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO product_published_snapshots
			(product_id, version, snapshot_json, published_at, tenant_id)
			VALUES (?, ?, ?, ?, ?)`, id, snapshot.Version, string(blob), now, tenantID).Error; err != nil {
			if isDuplicate(err) {
				return ErrConflict
			}
			return err
		}
		result = snapshot
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Store) SaveRevisionDraft(ctx context.Context, tenantID, id, baseVersion uint64, draft *Product) (*Product, error) {
	if draft == nil {
		return nil, ErrInvalid
	}
	blob, err := json.Marshal(draft)
	if err != nil {
		return nil, err
	}
	var result *Product
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		head, err := lockProductForPublish(tx, ctx, tenantID, id)
		if err != nil {
			return err
		}
		if head.Status != 2 || head.Version != baseVersion || draft.ID != id || draft.Version != baseVersion+1 {
			return ErrConflict
		}
		var row struct {
			BaseVersion   uint64 `gorm:"column:base_version"`
			TargetVersion uint64 `gorm:"column:target_version"`
			DraftJSON     []byte `gorm:"column:draft_json"`
		}
		if err := tx.Raw(`SELECT base_version, target_version, draft_json FROM product_revision_drafts
			WHERE tenant_id = ? AND product_id = ? LIMIT 1`, tenantID, id).Scan(&row).Error; err != nil {
			return err
		}
		if len(row.DraftJSON) > 0 {
			if row.BaseVersion != baseVersion || row.TargetVersion != draft.Version {
				return ErrConflict
			}
			var existing Product
			if err := json.Unmarshal(row.DraftJSON, &existing); err != nil {
				return err
			}
			if !reflect.DeepEqual(&existing, draft) {
				return ErrConflict
			}
			result = draft
			return nil
		}
		now := time.Now().UTC()
		if err := tx.Exec(`INSERT INTO product_revision_drafts
			(product_id, base_version, target_version, draft_json, created_at, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?)`, id, baseVersion, draft.Version, string(blob), now, now, tenantID).Error; err != nil {
			if isDuplicate(err) {
				return ErrConflict
			}
			return err
		}
		result = draft
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}

func (s *Store) GetProductRevision(ctx context.Context, tenantID, id uint64) (*Product, error) {
	var row struct {
		DraftJSON []byte `gorm:"column:draft_json"`
	}
	if err := s.db.WithContext(ctx).Raw(`SELECT draft_json FROM product_revision_drafts
		WHERE tenant_id = ? AND product_id = ? LIMIT 1`, tenantID, id).Scan(&row).Error; err != nil {
		return nil, err
	}
	if len(row.DraftJSON) == 0 {
		return nil, ErrNotFound
	}
	var product Product
	if err := json.Unmarshal(row.DraftJSON, &product); err != nil {
		return nil, err
	}
	if product.Options == nil {
		product.Options = []Option{}
	}
	if product.SKUs == nil {
		product.SKUs = []SKU{}
	}
	return &product, nil
}

func (s *Store) PublishRevision(ctx context.Context, tenantID, id, expectedVersion uint64) (*Product, error) {
	if expectedVersion < 2 {
		return nil, ErrConflict
	}
	var result *Product
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		head, err := lockProductForPublish(tx, ctx, tenantID, id)
		if err != nil {
			return err
		}
		if head.Status != 2 {
			return ErrConflict
		}
		if head.Version == expectedVersion+1 {
			snapshot, err := loadSnapshot(tx, ctx, tenantID, id, head.Version)
			if err != nil {
				return err
			}
			result = snapshot
			return nil
		}
		if head.Version != expectedVersion {
			return ErrConflict
		}
		var row struct {
			BaseVersion   uint64 `gorm:"column:base_version"`
			TargetVersion uint64 `gorm:"column:target_version"`
			DraftJSON     []byte `gorm:"column:draft_json"`
		}
		if err := tx.Raw(`SELECT base_version, target_version, draft_json FROM product_revision_drafts
			WHERE tenant_id = ? AND product_id = ? LIMIT 1`, tenantID, id).Scan(&row).Error; err != nil {
			return err
		}
		if len(row.DraftJSON) == 0 || row.BaseVersion != expectedVersion || row.TargetVersion != expectedVersion+1 {
			return ErrConflict
		}
		var published Product
		if err := json.Unmarshal(row.DraftJSON, &published); err != nil {
			return err
		}
		if published.ID != id || published.Version != row.TargetVersion || published.Status != 1 {
			return ErrConflict
		}
		previous, err := loadSnapshot(tx, ctx, tenantID, id, expectedVersion)
		if err != nil {
			if errors.Is(err, ErrNotFound) {
				return ErrConflict
			}
			return err
		}
		if len(previous.Options) != len(published.Options) {
			return ErrConflict
		}
		oldOptions := make(map[uint64]Option, len(previous.Options))
		for _, option := range previous.Options {
			oldOptions[option.ID] = option
		}
		for _, option := range published.Options {
			old, ok := oldOptions[option.ID]
			if !ok || old.Name != option.Name {
				return ErrConflict
			}
			oldValues := make(map[uint64]bool, len(old.Values))
			for _, value := range old.Values {
				oldValues[value.ID] = true
			}
			for _, value := range option.Values {
				if oldValues[value.ID] {
					continue
				}
				valueID := value.ID
				if valueID == 0 {
					var err error
					valueID, err = nextSequenceID(tx, "option_value")
					if err != nil {
						return err
					}
				}
				if err := tx.Exec(`INSERT INTO option_values (id, option_id, value, sort_order, tenant_id)
					VALUES (?, ?, ?, ?, ?)`, valueID, option.ID, value.Value, value.SortOrder, tenantID).Error; err != nil {
					if isDuplicate(err) {
						return ErrConflict
					}
					return err
				}
			}
		}
		now := time.Now().UTC()
		saleType := published.SaleType
		if saleType == "" {
			saleType = "IN_STOCK"
		}
		adminJSON := published.AdminJSON
		if adminJSON == "" {
			adminJSON = "{}"
		}
		updated := tx.Exec(`UPDATE products SET title = ?, ip_id = ?, brand_id = ?, series_id = ?,
			sale_type = ?, shipped_quantity = ?, cost_amount_minor = ?, cover_url = ?, admin_json = ?,
			status = 2, version = version + 1, updated_at = ?
			WHERE tenant_id = ? AND id = ? AND status = 2 AND version = ?`,
			published.Title, published.IPID, published.BrandID, published.SeriesID, saleType,
			published.ShippedQuantity, published.CostAmountMinor, published.CoverURL, adminJSON,
			now, tenantID, id, expectedVersion)
		if updated.Error != nil {
			return updated.Error
		}
		if updated.RowsAffected != 1 {
			return ErrConflict
		}
		oldSKUs := make(map[uint64]SKU, len(previous.SKUs))
		for _, sku := range previous.SKUs {
			oldSKUs[sku.ID] = sku
		}
		retained := make(map[uint64]bool, len(published.SKUs))
		for i := range published.SKUs {
			sku := &published.SKUs[i]
			if sku.ProductID == 0 {
				sku.ProductID = id
			}
			if old, exists := oldSKUs[sku.ID]; exists {
				if sku.Code != old.Code {
					return ErrConflict
				}
				res := tx.Exec(`UPDATE skus SET title = ?, external_code = ?, fulfillment_mode = ?,
					sale_amount_minor = ?, reference_amount_minor = ?, currency = ?, version = version + 1,
					status = 2, updated_at = ?
					WHERE tenant_id = ? AND id = ? AND product_id = ? AND status = 2`,
					sku.Title, sku.ExternalCode, sku.FulfillmentMode, sku.SaleAmountMinor,
					sku.ReferenceAmountMinor, sku.Currency, now, tenantID, sku.ID, id)
				if res.Error != nil {
					return res.Error
				}
				if res.RowsAffected != 1 {
					return ErrConflict
				}
			} else {
				skuID := sku.ID
				if skuID == 0 {
					var err error
					skuID, err = nextSequenceID(tx, "sku")
					if err != nil {
						return err
					}
					sku.ID = skuID
					for j := range sku.Selections {
						sku.Selections[j].SKUID = skuID
					}
				}
				if err := tx.Exec(`INSERT INTO skus
					(id, product_id, sku_code, title, status, fulfillment_mode, sale_amount_minor,
					 reference_amount_minor, currency, external_code, version, created_at, updated_at, tenant_id)
					VALUES (?, ?, ?, ?, 2, ?, ?, ?, ?, ?, 1, ?, ?, ?)`,
					sku.ID, id, sku.Code, sku.Title, sku.FulfillmentMode, sku.SaleAmountMinor,
					sku.ReferenceAmountMinor, sku.Currency, sku.ExternalCode, now, now, tenantID).Error; err != nil {
					if isDuplicate(err) {
						return ErrConflict
					}
					return err
				}
				for j := range sku.Selections {
					selection := &sku.Selections[j]
					selection.SKUID = sku.ID
					if err := tx.Exec(`INSERT INTO sku_selections (sku_id, option_id, option_value_id, tenant_id)
						VALUES (?, ?, ?, ?)`, sku.ID, selection.OptionID, selection.OptionValueID, tenantID).Error; err != nil {
						if isDuplicate(err) {
							return ErrConflict
						}
						return err
					}
				}
			}
			sku.Status = 2
			retained[sku.ID] = true
		}
		for _, old := range previous.SKUs {
			if retained[old.ID] {
				continue
			}
			res := tx.Exec(`UPDATE skus SET status = 3, version = version + 1, updated_at = ?
				WHERE tenant_id = ? AND id = ? AND product_id = ? AND status = 2`,
				now, tenantID, old.ID, id)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return ErrConflict
			}
		}
		published.Status = 2
		blob, err := json.Marshal(&published)
		if err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO product_published_snapshots
			(product_id, version, snapshot_json, published_at, tenant_id)
			VALUES (?, ?, ?, ?, ?)`, id, published.Version, string(blob), now, tenantID).Error; err != nil {
			if isDuplicate(err) {
				return ErrConflict
			}
			return err
		}
		deleted := tx.Exec(`DELETE FROM product_revision_drafts
			WHERE tenant_id = ? AND product_id = ? AND base_version = ? AND target_version = ?`,
			tenantID, id, expectedVersion, published.Version)
		if deleted.Error != nil {
			return deleted.Error
		}
		if deleted.RowsAffected != 1 {
			return ErrConflict
		}
		result = &published
		return nil
	})
	if err != nil {
		return nil, err
	}
	return result, nil
}
