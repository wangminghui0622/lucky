package store

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
)

// AdminProductExtra 存放在 products.admin_json，承载后台商品页的扩展字段。
type AdminProductExtra struct {
	TotalStock      uint64              `json:"totalStock"`
	FrozenStock     uint64              `json:"frozenStock"`
	SaleAmountMinor int64               `json:"saleAmountMinor"`
	HalfBodyImage   string              `json:"halfBodyImage"`
	ThumbURL        string              `json:"thumbUrl"`
	DetailIntro     string              `json:"detailIntro"`
	DetailImages    []string            `json:"detailImages"`
	DetailParams    []AdminProductParam `json:"detailParams"`
}

type AdminProductParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type AdminProductRow struct {
	ID              uint64    `gorm:"column:id;primaryKey"`
	ProductCode     string    `gorm:"column:product_code"`
	Title           string    `gorm:"column:title"`
	Status          int32     `gorm:"column:status"`
	Version         uint64    `gorm:"column:version"`
	IPID            uint64    `gorm:"column:ip_id"`
	BrandID         uint64    `gorm:"column:brand_id"`
	SeriesID        uint64    `gorm:"column:series_id"`
	SaleType        string    `gorm:"column:sale_type"`
	ShippedQuantity uint64    `gorm:"column:shipped_quantity"`
	CostAmountMinor int64     `gorm:"column:cost_amount_minor"`
	CoverURL        string    `gorm:"column:cover_url"`
	AdminJSON       string    `gorm:"column:admin_json"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"column:updated_at;autoUpdateTime"`
	TenantID        int64     `gorm:"column:tenant_id"`

	IPName     string `gorm:"->;column:ip_name"`
	BrandName  string `gorm:"->;column:brand_name"`
	SeriesName string `gorm:"->;column:series_name"`
}

func (AdminProductRow) TableName() string { return "products" }

func (r *AdminProductRow) Extra() AdminProductExtra {
	var extra AdminProductExtra
	if r.AdminJSON != "" {
		_ = json.Unmarshal([]byte(r.AdminJSON), &extra)
	}
	return extra
}

type AdminProductFilter struct {
	Keyword       string
	BrandID       uint64
	SeriesID      uint64
	IPID          uint64
	SaleType      string
	MinPriceMinor int64
	MaxPriceMinor int64
	SortBy        string
	SortOrder     string
	Status        int32
	Page          uint32
	PageSize      uint32
}

func (s *Store) adminProductBase(ctx context.Context, tenantID uint64) *gorm.DB {
	return s.db.WithContext(ctx).Table("products AS p").
		Joins("LEFT JOIN catalog_ips AS i ON i.id = p.ip_id AND i.tenant_id = p.tenant_id").
		Joins("LEFT JOIN catalog_brands AS b ON b.id = p.brand_id AND b.tenant_id = p.tenant_id").
		Joins("LEFT JOIN catalog_series AS sr ON sr.id = p.series_id AND sr.tenant_id = p.tenant_id").
		Where("p.tenant_id = ?", tenantID)
}

// adminProductSelect 是后台商品查询的公共 SELECT 字段列表。
const adminProductSelect = `p.id, p.product_code, p.title, p.status, p.version, p.ip_id, p.brand_id, p.series_id,
	p.sale_type, p.shipped_quantity, p.cost_amount_minor, p.cover_url, p.admin_json,
	p.created_at, p.updated_at, p.tenant_id,
	COALESCE(i.name, '') AS ip_name, COALESCE(b.name, '') AS brand_name, COALESCE(sr.name, '') AS series_name`

func (s *Store) ListAdminProducts(ctx context.Context, tenantID uint64, f AdminProductFilter) ([]AdminProductRow, int64, error) {
	q := s.adminProductBase(ctx, tenantID)
	if keyword := strings.TrimSpace(f.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		if productID, err := strconv.ParseUint(keyword, 10, 64); err == nil {
			q = q.Where("(p.id = ? OR p.title LIKE ? OR p.product_code LIKE ?)", productID, like, like)
		} else {
			q = q.Where("(p.title LIKE ? OR p.product_code LIKE ?)", like, like)
		}
	}
	if f.BrandID > 0 {
		q = q.Where("p.brand_id = ?", f.BrandID)
	}
	if f.SeriesID > 0 {
		q = q.Where("p.series_id = ?", f.SeriesID)
	}
	if f.IPID > 0 {
		q = q.Where("p.ip_id = ?", f.IPID)
	}
	if saleType := strings.TrimSpace(f.SaleType); saleType != "" {
		q = q.Where("p.sale_type = ?", saleType)
	}
	if f.MinPriceMinor > 0 {
		q = q.Where("p.cost_amount_minor >= ?", f.MinPriceMinor)
	}
	if f.MaxPriceMinor > 0 {
		q = q.Where("p.cost_amount_minor <= ?", f.MaxPriceMinor)
	}
	if f.Status > 0 {
		q = q.Where("p.status = ?", f.Status)
	}

	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "p.updated_at DESC, p.id DESC"
	column := ""
	switch f.SortBy {
	case "shippedQuantity":
		column = "p.shipped_quantity"
	case "costAmountMinor":
		column = "p.cost_amount_minor"
	}
	if column != "" {
		direction := "DESC"
		if strings.EqualFold(f.SortOrder, "asc") {
			direction = "ASC"
		}
		order = column + " " + direction + ", p.id DESC"
	}

	var rows []AdminProductRow
	if err := q.Select(adminProductSelect).
		Order(order).
		Offset(int((f.Page - 1) * f.PageSize)).
		Limit(int(f.PageSize)).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *Store) GetAdminProduct(ctx context.Context, tenantID, productID uint64) (*AdminProductRow, error) {
	var row AdminProductRow
	if err := s.adminProductBase(ctx, tenantID).
		Select(adminProductSelect).
		Where("p.id = ?", productID).
		Take(&row).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (s *Store) CreateAdminProduct(ctx context.Context, row *AdminProductRow) (*AdminProductRow, error) {
	if err := s.db.WithContext(ctx).Table("products").Create(row).Error; err != nil {
		if isDuplicate(err) {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	return s.GetAdminProduct(ctx, uint64(row.TenantID), row.ID)
}

func (s *Store) UpdateAdminProduct(ctx context.Context, row *AdminProductRow) (*AdminProductRow, error) {
	res := s.db.WithContext(ctx).Table("products").
		Where("tenant_id = ? AND id = ?", row.TenantID, row.ID).
		Updates(map[string]any{
			"title":             row.Title,
			"ip_id":             row.IPID,
			"brand_id":          row.BrandID,
			"series_id":         row.SeriesID,
			"sale_type":         row.SaleType,
			"cost_amount_minor": row.CostAmountMinor,
			"cover_url":         row.CoverURL,
			"admin_json":        row.AdminJSON,
		})
	if res.Error != nil {
		if isDuplicate(res.Error) {
			return nil, ErrDuplicate
		}
		return nil, res.Error
	}
	return s.GetAdminProduct(ctx, uint64(row.TenantID), row.ID)
}

// ValidateAdminProductRefs 校验 IP、品牌、系列存在，且系列属于该品牌。
func (s *Store) ValidateAdminProductRefs(ctx context.Context, tenantID, ipID, brandID, seriesID uint64) error {
	var count int64
	if err := s.db.WithContext(ctx).Table("catalog_ips").
		Where("tenant_id = ? AND id = ?", tenantID, ipID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	if err := s.db.WithContext(ctx).Table("catalog_brands").
		Where("tenant_id = ? AND id = ?", tenantID, brandID).Count(&count).Error; err != nil {
		return err
	}
	if count == 0 {
		return ErrNotFound
	}
	var seriesBrandID uint64
	if err := s.db.WithContext(ctx).Table("catalog_series").
		Select("brand_id").
		Where("tenant_id = ? AND id = ?", tenantID, seriesID).
		Take(&seriesBrandID).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return ErrNotFound
		}
		return err
	}
	if seriesBrandID != brandID {
		return ErrNotFound
	}
	return nil
}
