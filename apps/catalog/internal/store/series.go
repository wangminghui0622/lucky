package store

import (
	"context"

	"gorm.io/gorm"
)

type Series struct {
	ID         uint64 `gorm:"column:id"`
	Name       string `gorm:"column:name"`
	BrandID    uint64 `gorm:"column:brand_id"`
	BrandName  string `gorm:"column:brand_name"`
	SortWeight int32  `gorm:"column:sort_weight"`
}

func (s *Store) ListSeries(ctx context.Context, tenantID uint64, keyword string, brandID uint64, page, pageSize uint32) ([]Series, int64, error) {
	q := s.db.WithContext(ctx).Table("catalog_series AS s").
		Joins("JOIN catalog_brands AS b ON b.id = s.brand_id AND b.tenant_id = s.tenant_id").
		Where("s.tenant_id = ?", tenantID)
	if keyword != "" {
		q = q.Where("s.name LIKE ?", "%"+keyword+"%")
	}
	if brandID > 0 {
		q = q.Where("s.brand_id = ?", brandID)
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Series
	if err := q.Select("s.id, s.name, s.brand_id, b.name AS brand_name, s.sort_weight").
		Order("s.sort_weight DESC, s.id DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *Store) CreateSeries(ctx context.Context, tenantID, brandID uint64, name string, sortWeight int32) (*Series, error) {
	var brandName string
	if err := s.db.WithContext(ctx).Table("catalog_brands").
		Select("name").Where("tenant_id = ? AND id = ?", tenantID, brandID).
		Take(&brandName).Error; err != nil {
		return nil, ErrNotFound
	}
	err := s.db.WithContext(ctx).Table("catalog_series").Create(map[string]any{
		"tenant_id": tenantID, "name": name, "brand_id": brandID, "sort_weight": sortWeight,
		"created_at": gorm.Expr("NOW(3)"), "updated_at": gorm.Expr("NOW(3)"),
	}).Error
	if err != nil {
		if isDuplicate(err) {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	var row Series
	if err := s.db.WithContext(ctx).Table("catalog_series AS s").
		Select("s.id, s.name, s.brand_id, b.name AS brand_name, s.sort_weight").
		Joins("JOIN catalog_brands AS b ON b.id = s.brand_id AND b.tenant_id = s.tenant_id").
		Where("s.tenant_id = ? AND s.name = ? AND s.brand_id = ?", tenantID, name, brandID).
		Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) UpdateSeries(ctx context.Context, tenantID, seriesID, brandID uint64, name string, sortWeight int32) (*Series, error) {
	var brandName string
	if err := s.db.WithContext(ctx).Table("catalog_brands").
		Select("name").Where("tenant_id = ? AND id = ?", tenantID, brandID).
		Take(&brandName).Error; err != nil {
		return nil, ErrNotFound
	}
	res := s.db.WithContext(ctx).Table("catalog_series").
		Where("tenant_id = ? AND id = ?", tenantID, seriesID).
		Updates(map[string]any{
			"name": name, "brand_id": brandID, "sort_weight": sortWeight,
			"updated_at": gorm.Expr("NOW(3)"),
		})
	if res.Error != nil {
		if isDuplicate(res.Error) {
			return nil, ErrDuplicate
		}
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &Series{ID: seriesID, Name: name, BrandID: brandID, BrandName: brandName, SortWeight: sortWeight}, nil
}
