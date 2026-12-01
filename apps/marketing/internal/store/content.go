package store

import (
	"context"
	"errors"
	"time"

	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type AnnouncementRow struct {
	ID         uint64     `gorm:"column:id;primaryKey"`
	Title      string     `gorm:"column:title"`
	Type       int32      `gorm:"column:type"`
	PublishAt  *time.Time `gorm:"column:publish_at"`
	Visible    int64      `gorm:"column:visible"`
	JumpType   string     `gorm:"column:jump_type"`
	JumpTarget string     `gorm:"column:jump_target"`
	Content    string     `gorm:"column:content"`
	CreatedAt  time.Time  `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt  time.Time  `gorm:"column:updated_at;autoUpdateTime"`
	TenantID   int64      `gorm:"column:tenant_id"`
}

func (AnnouncementRow) TableName() string { return "announcements" }

type BannerRow struct {
	ID              uint64    `gorm:"column:id;primaryKey"`
	Position        int32     `gorm:"column:position"`
	Type            string    `gorm:"column:banner_type"`
	Name            string    `gorm:"column:name"`
	ImageURL        string    `gorm:"column:image_url"`
	Visible         int64     `gorm:"column:visible"`
	TargetPoolID    int64     `gorm:"column:target_pool_id"`
	PopupType       string    `gorm:"column:popup_type"`
	PopupTargetType string    `gorm:"column:popup_target_type"`
	PopupTargetID   string    `gorm:"column:popup_target_id"`
	PopupContent    string    `gorm:"column:popup_content"`
	CreatedAt       time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt       time.Time `gorm:"column:updated_at;autoUpdateTime"`
	TenantID        int64     `gorm:"column:tenant_id"`
}

func (BannerRow) TableName() string { return "banners" }

type PopupRow struct {
	ID            uint64    `gorm:"column:id;primaryKey"`
	ActiveDisplay int64     `gorm:"column:active_display"`
	Status        string    `gorm:"column:status"`
	SortOrder     int32     `gorm:"column:sort_order"`
	Name          string    `gorm:"column:name"`
	Type          string    `gorm:"column:popup_type"`
	Condition     string    `gorm:"column:condition_text"`
	JumpType      string    `gorm:"column:jump_type"`
	JumpTarget    string    `gorm:"column:jump_target"`
	ImageURL      string    `gorm:"column:image_url"`
	Content       string    `gorm:"column:content"`
	CreatedAt     time.Time `gorm:"column:created_at;autoCreateTime"`
	UpdatedAt     time.Time `gorm:"column:updated_at;autoUpdateTime"`
	TenantID      int64     `gorm:"column:tenant_id"`
}

func (PopupRow) TableName() string { return "popups" }

type ContentStore struct {
	db *gorm.DB
}

func NewContentStore(db *gorm.DB) *ContentStore { return &ContentStore{db: db} }

func (s *ContentStore) ListAnnouncements(ctx context.Context, tenantID uint64, page, pageSize uint32) ([]AnnouncementRow, int64, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&AnnouncementRow{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []AnnouncementRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("id DESC").
		Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *ContentStore) GetAnnouncement(ctx context.Context, tenantID, id uint64) (*AnnouncementRow, error) {
	var row AnnouncementRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (s *ContentStore) UpsertAnnouncement(ctx context.Context, row *AnnouncementRow) (*AnnouncementRow, error) {
	if row.ID == 0 {
		if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
			return nil, err
		}
		return row, nil
	}
	result := s.db.WithContext(ctx).Model(&AnnouncementRow{}).
		Where("tenant_id = ? AND id = ?", row.TenantID, row.ID).
		Updates(map[string]any{
			"title": row.Title, "type": row.Type, "publish_at": row.PublishAt, "visible": row.Visible,
			"jump_type": row.JumpType, "jump_target": row.JumpTarget, "content": row.Content,
		})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return s.GetAnnouncement(ctx, uint64(row.TenantID), row.ID)
}

func (s *ContentStore) ListBanners(ctx context.Context, tenantID uint64, page, pageSize uint32) ([]BannerRow, int64, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&BannerRow{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []BannerRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("id DESC").
		Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *ContentStore) GetBanner(ctx context.Context, tenantID, id uint64) (*BannerRow, error) {
	var row BannerRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (s *ContentStore) UpsertBanner(ctx context.Context, row *BannerRow) (*BannerRow, error) {
	if row.ID == 0 {
		if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
			return nil, err
		}
		return row, nil
	}
	result := s.db.WithContext(ctx).Model(&BannerRow{}).
		Where("tenant_id = ? AND id = ?", row.TenantID, row.ID).
		Updates(map[string]any{
			"position": row.Position, "banner_type": row.Type, "name": row.Name, "image_url": row.ImageURL,
			"visible": row.Visible, "target_pool_id": row.TargetPoolID, "popup_type": row.PopupType,
			"popup_target_type": row.PopupTargetType, "popup_target_id": row.PopupTargetID, "popup_content": row.PopupContent,
		})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return s.GetBanner(ctx, uint64(row.TenantID), row.ID)
}

func (s *ContentStore) ListPopups(ctx context.Context, tenantID uint64, page, pageSize uint32) ([]PopupRow, int64, error) {
	var total int64
	if err := s.db.WithContext(ctx).Model(&PopupRow{}).Where("tenant_id = ?", tenantID).Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var rows []PopupRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ?", tenantID).Order("sort_order DESC, id DESC").
		Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&rows).Error; err != nil {
		return nil, 0, err
	}
	return rows, total, nil
}

func (s *ContentStore) GetPopup(ctx context.Context, tenantID, id uint64) (*PopupRow, error) {
	var row PopupRow
	if err := s.db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenantID, id).Take(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrNotFound
		}
		return nil, err
	}
	return &row, nil
}

func (s *ContentStore) UpsertPopup(ctx context.Context, row *PopupRow) (*PopupRow, error) {
	if row.ID == 0 {
		if err := s.db.WithContext(ctx).Create(row).Error; err != nil {
			return nil, err
		}
		return row, nil
	}
	result := s.db.WithContext(ctx).Model(&PopupRow{}).
		Where("tenant_id = ? AND id = ?", row.TenantID, row.ID).
		Updates(map[string]any{
			"active_display": row.ActiveDisplay, "status": row.Status, "sort_order": row.SortOrder,
			"name": row.Name, "popup_type": row.Type, "condition_text": row.Condition,
			"jump_type": row.JumpType, "jump_target": row.JumpTarget, "image_url": row.ImageURL, "content": row.Content,
		})
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return s.GetPopup(ctx, uint64(row.TenantID), row.ID)
}
