package store

import (
	"context"
	"errors"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrDuplicate = errors.New("duplicate")
	ErrNotFound  = errors.New("not found")
)

type IP struct {
	ID         uint64 `gorm:"column:id"`
	Name       string `gorm:"column:name"`
	SortWeight int32  `gorm:"column:sort_weight"`
}

type Brand struct {
	ID   uint64 `gorm:"column:id"`
	Name string `gorm:"column:name"`
	Logo string `gorm:"column:logo"`
}

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

func (s *Store) ListIPs(ctx context.Context, tenantID uint64, keyword string, page, pageSize uint32) ([]IP, int64, error) {
	q := s.db.WithContext(ctx).Table("catalog_ips").Where("tenant_id = ?", tenantID)
	if keyword != "" {
		q = q.Where("name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []IP
	if err := q.Select("id, name, sort_weight").
		Order("sort_weight DESC, id DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *Store) CreateIP(ctx context.Context, tenantID uint64, name string, sortWeight int32) (*IP, error) {
	err := s.db.WithContext(ctx).Exec(
		"INSERT INTO catalog_ips (tenant_id, name, sort_weight, created_at, updated_at) VALUES (?,?,?,NOW(3),NOW(3))",
		tenantID, name, sortWeight,
	).Error
	if err != nil {
		if isDuplicate(err) {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	var row IP
	if err := s.db.WithContext(ctx).Table("catalog_ips").
		Select("id, name, sort_weight").
		Where("tenant_id = ? AND name = ?", tenantID, name).
		Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) UpdateIP(ctx context.Context, tenantID, ipID uint64, name string, sortWeight int32) (*IP, error) {
	res := s.db.WithContext(ctx).Exec(
		"UPDATE catalog_ips SET name=?, sort_weight=?, updated_at=NOW(3) WHERE tenant_id=? AND id=?",
		name, sortWeight, tenantID, ipID,
	)
	if res.Error != nil {
		if isDuplicate(res.Error) {
			return nil, ErrDuplicate
		}
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &IP{ID: ipID, Name: name, SortWeight: sortWeight}, nil
}

func (s *Store) ListBrands(ctx context.Context, tenantID uint64, keyword string, page, pageSize uint32) ([]Brand, int64, error) {
	q := s.db.WithContext(ctx).Table("catalog_brands").Where("tenant_id = ?", tenantID)
	if keyword != "" {
		q = q.Where("name LIKE ?", "%"+keyword+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []Brand
	if err := q.Select("id, name, logo").
		Order("id DESC").
		Offset(int((page - 1) * pageSize)).
		Limit(int(pageSize)).
		Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *Store) CreateBrand(ctx context.Context, tenantID uint64, name, logo string) (*Brand, error) {
	err := s.db.WithContext(ctx).Exec(
		"INSERT INTO catalog_brands (tenant_id, name, logo, created_at, updated_at) VALUES (?,?,?,NOW(3),NOW(3))",
		tenantID, name, logo,
	).Error
	if err != nil {
		if isDuplicate(err) {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	var row Brand
	if err := s.db.WithContext(ctx).Table("catalog_brands").
		Select("id, name, logo").
		Where("tenant_id = ? AND name = ?", tenantID, name).
		Take(&row).Error; err != nil {
		return nil, err
	}
	return &row, nil
}

func (s *Store) UpdateBrand(ctx context.Context, tenantID, brandID uint64, name, logo string) (*Brand, error) {
	res := s.db.WithContext(ctx).Exec(
		"UPDATE catalog_brands SET name=?, logo=?, updated_at=NOW(3) WHERE tenant_id=? AND id=?",
		name, logo, tenantID, brandID,
	)
	if res.Error != nil {
		if isDuplicate(res.Error) {
			return nil, ErrDuplicate
		}
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &Brand{ID: brandID, Name: name, Logo: logo}, nil
}

func isDuplicate(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062
}
