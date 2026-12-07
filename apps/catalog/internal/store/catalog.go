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
	err := s.db.WithContext(ctx).Table("catalog_ips").Create(map[string]any{
		"tenant_id": tenantID, "name": name, "sort_weight": sortWeight,
		"created_at": gorm.Expr("NOW(3)"), "updated_at": gorm.Expr("NOW(3)"),
	}).Error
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
	res := s.db.WithContext(ctx).Table("catalog_ips").
		Where("tenant_id = ? AND id = ?", tenantID, ipID).
		Updates(map[string]any{
			"name": name, "sort_weight": sortWeight, "updated_at": gorm.Expr("NOW(3)"),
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
	err := s.db.WithContext(ctx).Table("catalog_brands").Create(map[string]any{
		"tenant_id": tenantID, "name": name, "logo": logo,
		"created_at": gorm.Expr("NOW(3)"), "updated_at": gorm.Expr("NOW(3)"),
	}).Error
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
	res := s.db.WithContext(ctx).Table("catalog_brands").
		Where("tenant_id = ? AND id = ?", tenantID, brandID).
		Updates(map[string]any{
			"name": name, "logo": logo, "updated_at": gorm.Expr("NOW(3)"),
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
	return &Brand{ID: brandID, Name: name, Logo: logo}, nil
}

func isDuplicate(err error) bool {
	var me *mysql.MySQLError
	return errors.As(err, &me) && me.Number == 1062
}
