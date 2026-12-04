package store

import (
	"context"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

// 宝箱模板状态（box_templates.status）。
const (
	boxTemplateDisabled int32 = 0 // 0 停用
	boxTemplateEnabled  int32 = 1 // 1 启用
)

type BoxTemplate struct {
	ID             int64         `json:"id"`
	Name           string        `json:"name"`
	Description    string        `json:"description"`
	ImageURL       string        `json:"imageUrl"`
	ExpiresDays    int32         `json:"expiresDays"`
	DailyOpenLimit int32         `json:"dailyOpenLimit"`
	Status         int32         `json:"status"`
	CreatedAt      time.Time     `json:"createdAt"`
	UpdatedAt      time.Time     `json:"updatedAt"`
	DropItems      []BoxDropItem `json:"dropItems" gorm:"-"`
}

type BoxDropInput struct {
	ItemNo    int32
	SkuID     int64
	Name      string
	ImageURL  string
	Weight    int32
	Quantity  int32
	Remaining int32
}

type BoxTemplateInput struct {
	Name           string
	Description    string
	ImageURL       string
	ExpiresDays    int32
	DailyOpenLimit int32
	Status         int32
	DropItems      []BoxDropInput
}

func (s *Store) ListBoxTemplates(ctx context.Context, offset, limit int) ([]BoxTemplate, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	var templates []BoxTemplate
	if err := s.db.WithContext(ctx).Raw(`SELECT id, name, description, image_url, expires_days,
		daily_open_limit, status, created_at, updated_at
		FROM box_templates WHERE tenant_id = ? ORDER BY id DESC LIMIT ? OFFSET ?`,
		tenant, limit, offset).Scan(&templates).Error; err != nil {
		return nil, err
	}
	for i := range templates {
		drops, err := s.loadBoxDropItems(ctx, tenant, templates[i].ID)
		if err != nil {
			return nil, err
		}
		templates[i].DropItems = drops
	}
	return templates, nil
}

func (s *Store) GetBoxTemplate(ctx context.Context, templateID int64) (*BoxTemplate, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	return s.getBoxTemplate(ctx, s.db, tenant, templateID)
}

func (s *Store) CreateBoxTemplate(ctx context.Context, in BoxTemplateInput) (*BoxTemplate, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if err := validateBoxTemplate(in); err != nil {
		return nil, err
	}
	var id int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO box_templates
			(tenant_id, name, description, image_url, expires_days, daily_open_limit, status, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
			tenant, in.Name, in.Description, in.ImageURL, in.ExpiresDays, in.DailyOpenLimit, in.Status).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
			return err
		}
		return insertBoxDropItems(ctx, tx, tenant, id, in.DropItems)
	})
	if err != nil {
		return nil, err
	}
	return s.GetBoxTemplate(ctx, id)
}

func (s *Store) UpdateBoxTemplate(ctx context.Context, templateID int64, in BoxTemplateInput) (*BoxTemplate, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if templateID <= 0 {
		return nil, fmt.Errorf("%w: template_id required", ErrInvalid)
	}
	if err := validateBoxTemplate(in); err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing BoxTemplate
		res := tx.Raw(`SELECT id FROM box_templates WHERE tenant_id=? AND id=? FOR UPDATE`, tenant, templateID).Scan(&existing)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if err := tx.Exec(`UPDATE box_templates SET name=?, description=?, image_url=?, expires_days=?,
			daily_open_limit=?, status=?, updated_at=NOW() WHERE tenant_id=? AND id=?`,
			in.Name, in.Description, in.ImageURL, in.ExpiresDays, in.DailyOpenLimit, in.Status, tenant, templateID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM box_drop_items WHERE tenant_id=? AND template_id=?`, tenant, templateID).Error; err != nil {
			return err
		}
		return insertBoxDropItems(ctx, tx, tenant, templateID, in.DropItems)
	})
	if err != nil {
		return nil, err
	}
	return s.GetBoxTemplate(ctx, templateID)
}

func (s *Store) getBoxTemplate(ctx context.Context, tx *gorm.DB, tenant, templateID int64) (*BoxTemplate, error) {
	var t BoxTemplate
	res := tx.WithContext(ctx).Raw(`SELECT id, name, description, image_url, expires_days,
		daily_open_limit, status, created_at, updated_at
		FROM box_templates WHERE tenant_id=? AND id=?`, tenant, templateID).Scan(&t)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	drops, err := s.loadBoxDropItems(ctx, tenant, templateID)
	if err != nil {
		return nil, err
	}
	t.DropItems = drops
	return &t, nil
}

func (s *Store) loadBoxDropItems(ctx context.Context, tenant, templateID int64) ([]BoxDropItem, error) {
	var drops []BoxDropItem
	err := s.db.WithContext(ctx).Raw(`SELECT item_no, sku_id, name, image_url, weight, quantity, remaining
		FROM box_drop_items WHERE tenant_id=? AND template_id=? ORDER BY item_no`,
		tenant, templateID).Scan(&drops).Error
	if err != nil {
		return nil, err
	}
	var total int64
	for _, d := range drops {
		if d.Weight > 0 && (d.Quantity < 0 || d.Remaining > 0) {
			total += int64(d.Weight)
		}
	}
	for i := range drops {
		if total > 0 && drops[i].Weight > 0 {
			drops[i].Probability = fmt.Sprintf("%.2f%%", float64(drops[i].Weight)*100/float64(total))
		}
	}
	return drops, nil
}

func insertBoxDropItems(ctx context.Context, tx *gorm.DB, tenant, templateID int64, drops []BoxDropInput) error {
	for _, d := range drops {
		if err := tx.WithContext(ctx).Exec(`INSERT INTO box_drop_items
			(tenant_id, template_id, item_no, sku_id, name, image_url, weight, quantity, remaining, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
			tenant, templateID, d.ItemNo, d.SkuID, d.Name, d.ImageURL, d.Weight, d.Quantity, d.Remaining).Error; err != nil {
			return err
		}
	}
	return nil
}

func validateBoxTemplate(in BoxTemplateInput) error {
	in.Name = strings.TrimSpace(in.Name)
	if in.Name == "" || len(in.Name) > 128 {
		return fmt.Errorf("%w: invalid box template name", ErrInvalid)
	}
	if in.ExpiresDays < 0 || in.DailyOpenLimit < 0 || (in.Status != boxTemplateDisabled && in.Status != boxTemplateEnabled) {
		return fmt.Errorf("%w: invalid box template config", ErrInvalid)
	}
	if len(in.DropItems) == 0 {
		return fmt.Errorf("%w: drop items required", ErrInvalid)
	}
	seen := make(map[int32]struct{}, len(in.DropItems))
	var positiveWeight bool
	for _, d := range in.DropItems {
		if d.ItemNo <= 0 || strings.TrimSpace(d.Name) == "" || d.Weight < 0 {
			return fmt.Errorf("%w: invalid drop item", ErrInvalid)
		}
		if _, ok := seen[d.ItemNo]; ok {
			return fmt.Errorf("%w: duplicate drop item_no", ErrInvalid)
		}
		seen[d.ItemNo] = struct{}{}
		if d.Weight > 0 {
			positiveWeight = true
		}
		if d.Quantity >= 0 && (d.Remaining < 0 || d.Remaining > d.Quantity) {
			return fmt.Errorf("%w: invalid drop stock", ErrInvalid)
		}
	}
	if !positiveWeight {
		return fmt.Errorf("%w: at least one positive drop weight is required", ErrInvalid)
	}
	return nil
}
