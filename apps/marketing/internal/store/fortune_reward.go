package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type FortuneRewardRow struct {
	ID             uint64     `gorm:"column:id;primaryKey"`
	TenantID       int64      `gorm:"column:tenant_id"`
	Name           string     `gorm:"column:name"`
	ExchangePoints int64      `gorm:"column:exchange_points"`
	DirectBuyMinor int64      `gorm:"column:direct_buy_minor"`
	Stock          int32      `gorm:"column:stock"`
	StartAt        *time.Time `gorm:"column:start_at"`
	EndAt          *time.Time `gorm:"column:end_at"`
	CashbackMinor  int64      `gorm:"column:cashback_minor"`
	RewardsJSON    string     `gorm:"column:rewards_json"`
	CoverURL       string     `gorm:"column:cover_url"`
	Tag            string     `gorm:"column:tag"`
	Enabled        int64      `gorm:"column:enabled"`
	CreatedAt      time.Time  `gorm:"column:created_at"`
	UpdatedAt      time.Time  `gorm:"column:updated_at"`
}

func (FortuneRewardRow) TableName() string { return "fortune_rewards" }

type FortuneRewardStore struct {
	db *gorm.DB
}

func NewFortuneRewardStore(db *gorm.DB) *FortuneRewardStore { return &FortuneRewardStore{db: db} }

func (s *FortuneRewardStore) List(ctx context.Context, tenantID uint64, page, pageSize uint32) ([]FortuneRewardRow, int64, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&FortuneRewardRow{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []FortuneRewardRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).
		Order("id DESC").Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).
		Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *FortuneRewardStore) Get(ctx context.Context, tenantID, id uint64) (*FortuneRewardRow, error) {
	var row FortuneRewardRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (s *FortuneRewardStore) Upsert(ctx context.Context, row *FortuneRewardRow) (*FortuneRewardRow, error) {
	if row.ID == 0 {
		if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
			return nil, err
		}
		return s.Get(ctx, uint64(row.TenantID), row.ID)
	}
	result := s.db.WithContext(ctx).Model(&FortuneRewardRow{}).
		Where("tenant_id = ? AND id = ?", row.TenantID, row.ID).
		Updates(map[string]any{
			"name": row.Name, "exchange_points": row.ExchangePoints, "direct_buy_minor": row.DirectBuyMinor,
			"stock": row.Stock, "start_at": row.StartAt, "end_at": row.EndAt, "cashback_minor": row.CashbackMinor,
			"rewards_json": row.RewardsJSON, "cover_url": row.CoverURL, "tag": row.Tag, "enabled": row.Enabled,
		})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return s.Get(ctx, uint64(row.TenantID), row.ID)
}
