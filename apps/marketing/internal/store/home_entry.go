package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type HomeEntryRow struct {
	ID         uint64    `gorm:"column:id;primaryKey"`
	TenantID   int64     `gorm:"column:tenant_id"`
	Key        string    `gorm:"column:entry_key"`
	Name       string    `gorm:"column:name"`
	Icon       string    `gorm:"column:icon"`
	IconURL    string    `gorm:"column:icon_url"`
	Background string    `gorm:"column:background"`
	Action     string    `gorm:"column:action"`
	Path       string    `gorm:"column:path"`
	Sort       int32     `gorm:"column:sort"`
	Visible    int64     `gorm:"column:visible"`
	CreatedAt  time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time `gorm:"column:updated_at;autoUpdateTime"`
}

func (HomeEntryRow) TableName() string { return "home_entries" }

func (s *ContentStore) ListHomeEntries(ctx context.Context, tenantID uint64, visibleOnly bool) ([]HomeEntryRow, error) {
	query := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID)
	if visibleOnly {
		query = query.Where("visible = 1")
	}
	var rows []HomeEntryRow
	if err := query.Order("sort ASC, id ASC").Find(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *ContentStore) UpsertHomeEntries(ctx context.Context, tenantID int64, rows []HomeEntryRow) ([]HomeEntryRow, error) {
	err := s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range rows {
			row := rows[i]
			row.ID = 0
			row.TenantID = tenantID
			if err := tx.Clauses(clause.OnConflict{
				Columns: []clause.Column{{Name: "tenant_id"}, {Name: "entry_key"}},
				DoUpdates: clause.AssignmentColumns([]string{
					"name", "icon", "icon_url", "background", "action", "path", "sort", "visible", "updated_at",
				}),
			}).Create(&row).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.ListHomeEntries(ctx, uint64(tenantID), false)
}

func (s *ContentStore) GetHomeEntry(ctx context.Context, tenantID uint64, key string) (*HomeEntryRow, error) {
	var row HomeEntryRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND entry_key = ?", tenantID, key).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}
