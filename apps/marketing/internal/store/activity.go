package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

type ActivityRow struct {
	ID           uint64     `gorm:"column:id;primaryKey"`
	ActivityKey  string     `gorm:"column:activity_key"`
	Name         string     `gorm:"column:name"`
	Description  string     `gorm:"column:description"`
	Protocol     string     `gorm:"column:protocol"`
	Enabled      int64      `gorm:"column:enabled"`
	StartAt      *time.Time `gorm:"column:start_at"`
	EndAt        *time.Time `gorm:"column:end_at"`
	DailyStart   string     `gorm:"column:daily_start"`
	DailyEnd     string     `gorm:"column:daily_end"`
	ImagesJSON   string     `gorm:"column:images_json"`
	ImageMapJSON string     `gorm:"column:image_map_json"`
	ParamsJSON   string     `gorm:"column:params_json"`
	CreatedAt    time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt    time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	TenantID     int64      `gorm:"column:tenant_id"`
}

func (ActivityRow) TableName() string { return "activities" }

func (s *ContentStore) ListActivities(ctx context.Context, tenantID uint64, keyword string, page, pageSize uint32) ([]ActivityRow, int64, error) {
	q := s.db.WithContext(ctx).Model(&ActivityRow{}).Where("tenant_id = ?", tenantID)
	if keyword != "" {
		q = q.Where("name LIKE ? OR activity_key LIKE ?", "%"+keyword+"%", "%"+keyword+"%")
	}
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []ActivityRow
	if err := q.Order("id DESC").Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *ContentStore) GetActivity(ctx context.Context, tenantID, id uint64) (*ActivityRow, error) {
	var row ActivityRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (s *ContentStore) UpsertActivity(ctx context.Context, row *ActivityRow) (*ActivityRow, error) {
	if row.ID == 0 {
		if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
			return nil, err
		}
		return row, nil
	}
	result := s.db.WithContext(ctx).Model(&ActivityRow{}).
		Where("tenant_id = ? AND id = ?", row.TenantID, row.ID).
		Updates(map[string]any{
			"activity_key": row.ActivityKey, "name": row.Name, "description": row.Description, "protocol": row.Protocol,
			"enabled": row.Enabled, "start_at": row.StartAt, "end_at": row.EndAt, "daily_start": row.DailyStart,
			"daily_end": row.DailyEnd, "images_json": row.ImagesJSON, "image_map_json": row.ImageMapJSON, "params_json": row.ParamsJSON,
		})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return s.GetActivity(ctx, uint64(row.TenantID), row.ID)
}
