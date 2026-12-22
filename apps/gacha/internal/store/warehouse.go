package store

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 吉仓物品类型（user_warehouse_items.item_type）。
const (
	WarehouseItemGoods int32 = 1 // 1 商品
	WarehouseItemBox   int32 = 2 // 2 宝箱
)

// 吉仓物品状态（user_warehouse_items.status）。
const (
	WarehouseStatusInWarehouse int32 = 1 // 1 在仓
	WarehouseStatusOpened      int32 = 2 // 2 已开箱/已使用
	WarehouseStatusExpired     int32 = 3 // 3 已过期
	WarehouseStatusShipped     int32 = 4 // 4 已发货
)

type WarehouseItem struct {
	ID              int64         `json:"id"`
	UserID          int64         `json:"userId"`
	ItemType        int32         `json:"itemType"`
	SourceType      string        `json:"sourceType"`
	SourceRequestID string        `json:"sourceRequestId"`
	SourceKey       string        `json:"sourceKey"`
	PoolID          int64         `json:"poolId"`
	PrizeIndex      int32         `json:"prizeIndex"`
	BoxTemplateID   int64         `json:"boxTemplateId"`
	SkuID           int64         `json:"skuId"`
	Name            string        `json:"name"`
	ImageURL        string        `json:"imageUrl"`
	Quantity        int32         `json:"quantity"`
	Status          int32         `json:"status"`
	ExpiresAt       *time.Time    `json:"expiresAt"`
	OpenedAt        *time.Time    `json:"openedAt"`
	CreatedAt       time.Time     `json:"createdAt"`
	DropItems       []BoxDropItem `json:"dropItems,omitempty" gorm:"-"`
}

type BoxDropItem struct {
	ItemNo      int32  `json:"itemNo"`
	SkuID       int64  `json:"skuId"`
	Name        string `json:"name"`
	ImageURL    string `json:"imageUrl"`
	Weight      int32  `json:"weight"`
	Probability string `json:"probability" gorm:"-"`
	Quantity    int32  `json:"quantity"`
	Remaining   int32  `json:"remaining"`
}

type BoxOpenRecord struct {
	ID           int64     `json:"id"`
	BoxItemID    int64     `json:"boxItemId"`
	RequestID    string    `json:"requestId"`
	ResultItemID int64     `json:"resultItemId"`
	ItemNo       int32     `json:"itemNo"`
	SkuID        int64     `json:"skuId"`
	Name         string    `json:"name"`
	CreatedAt    time.Time `json:"createdAt"`
}

type AddWarehouseItemInput struct {
	SourceKey       string
	UserID          int64
	ItemType        int32
	SourceType      string
	SourceRequestID string
	PoolID          int64
	PrizeIndex      int32
	BoxTemplateID   int64
	SkuID           int64
	Name            string
	ImageURL        string
	Quantity        int32
	ExpiresAt       *time.Time
}

// MarkWarehouseItemsShipped 用户提交发货申请后，把对应吉仓商品标记为已发货。
func (s *Store) MarkWarehouseItemsShipped(ctx context.Context, userID int64, itemIDs []int64) (int64, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return 0, err
	}
	if userID <= 0 || len(itemIDs) == 0 {
		return 0, nil
	}
	res := s.db.WithContext(ctx).Table("user_warehouse_items").
		Where("tenant_id = ? AND user_id = ? AND id IN ? AND status = ? AND item_type = ?",
			tenant, userID, itemIDs, WarehouseStatusInWarehouse, WarehouseItemGoods).
		Updates(map[string]any{"status": WarehouseStatusShipped, "updated_at": time.Now()})
	return res.RowsAffected, res.Error
}

// TransferWarehouseItems 吉市成交后把卖家吉仓商品过户给买家。要求全部商品归属卖家、在库且为实物。
func (s *Store) TransferWarehouseItems(ctx context.Context, fromUserID, toUserID int64, itemIDs []int64) (int64, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return 0, err
	}
	if fromUserID <= 0 || toUserID <= 0 || fromUserID == toUserID || len(itemIDs) == 0 {
		return 0, fmt.Errorf("%w: invalid transfer request", ErrInvalid)
	}
	seen := make(map[int64]struct{}, len(itemIDs))
	unique := make([]int64, 0, len(itemIDs))
	for _, id := range itemIDs {
		if id <= 0 {
			return 0, fmt.Errorf("%w: invalid item id", ErrInvalid)
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		unique = append(unique, id)
	}
	var updated int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var items []WarehouseItem
		if err := tx.Table("user_warehouse_items").
			Select("id, user_id, item_type, status").
			Where("tenant_id = ? AND user_id = ? AND id IN ?", tenant, fromUserID, unique).
			Clauses(clause.Locking{Strength: "UPDATE"}).
			Find(&items).Error; err != nil {
			return err
		}
		if len(items) != len(unique) {
			return fmt.Errorf("%w: warehouse item not found or not owned", ErrNotFound)
		}
		for _, item := range items {
			if item.Status != WarehouseStatusInWarehouse || item.ItemType != WarehouseItemGoods {
				return fmt.Errorf("%w: warehouse item not transferable", ErrConflict)
			}
		}
		res := tx.Table("user_warehouse_items").
			Where("tenant_id = ? AND user_id = ? AND id IN ? AND status = ? AND item_type = ?",
				tenant, fromUserID, unique, WarehouseStatusInWarehouse, WarehouseItemGoods).
			Updates(map[string]any{"user_id": toUserID, "updated_at": time.Now()})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected != int64(len(unique)) {
			return fmt.Errorf("%w: warehouse transfer conflict", ErrConflict)
		}
		updated = res.RowsAffected
		return nil
	})
	return updated, err
}

// ListAdminWarehouseOrders 后台按用户/来源/商品名筛选所有用户的吉仓商品。
func (s *Store) ListAdminWarehouseOrders(ctx context.Context, keyword string, status int32, offset, limit int) ([]WarehouseItem, int64, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, 0, err
	}
	if limit <= 0 || limit > 100 {
		limit = 15
	}
	if offset < 0 {
		offset = 0
	}
	build := func() *gorm.DB {
		q := s.db.WithContext(ctx).Table("user_warehouse_items").Where("tenant_id = ?", tenant)
		keyword = strings.TrimSpace(keyword)
		if keyword != "" {
			if userID, parseErr := strconv.ParseInt(keyword, 10, 64); parseErr == nil {
				q = q.Where("user_id = ?", userID)
			} else {
				like := "%" + keyword + "%"
				q = q.Where("(name LIKE ? OR source_request_id LIKE ? OR source_key LIKE ?)", like, like, like)
			}
		}
		if status > 0 {
			q = q.Where("status = ?", status)
		}
		return q
	}
	var total int64
	if err := build().Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []WarehouseItem
	if err := build().
		Select(`id, user_id, item_type, source_type, source_request_id, source_key, pool_id, prize_index,
			box_template_id, sku_id, name, image_url, quantity, status, expires_at, opened_at, created_at`).
		Order("id DESC").Offset(offset).Limit(limit).Scan(&items).Error; err != nil {
		return nil, 0, err
	}
	return items, total, nil
}

func (s *Store) AddWarehouseItem(ctx context.Context, in AddWarehouseItemInput) (*WarehouseItem, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	in.SourceKey = strings.TrimSpace(in.SourceKey)
	if in.SourceKey == "" || in.UserID <= 0 || in.Name == "" {
		return nil, fmt.Errorf("%w: source_key/user_id/name required", ErrInvalid)
	}
	if in.ItemType != WarehouseItemGoods && in.ItemType != WarehouseItemBox {
		return nil, fmt.Errorf("%w: invalid item_type", ErrInvalid)
	}
	if in.Quantity <= 0 {
		in.Quantity = 1
	}
	if err := s.db.WithContext(ctx).Exec(`INSERT IGNORE INTO user_warehouse_items
		(tenant_id, user_id, item_type, source_type, source_request_id, source_key, pool_id, prize_index,
		 box_template_id, sku_id, name, image_url, quantity, status, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 1, ?, NOW(), NOW())`,
		tenant, in.UserID, in.ItemType, in.SourceType, in.SourceRequestID, in.SourceKey,
		in.PoolID, in.PrizeIndex, in.BoxTemplateID, in.SkuID, in.Name, in.ImageURL,
		in.Quantity, in.ExpiresAt).Error; err != nil {
		return nil, err
	}
	return s.getWarehouseItemBySource(ctx, tenant, in.SourceKey)
}

func (s *Store) GetWarehouseItem(ctx context.Context, userID, itemID int64) (*WarehouseItem, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if itemID <= 0 {
		return nil, fmt.Errorf("%w: item_id required", ErrInvalid)
	}
	item, err := s.getWarehouseItem(ctx, tenant, itemID, userID)
	if err != nil {
		return nil, err
	}
	if err := s.fillDropItems(ctx, tenant, item); err != nil {
		return nil, err
	}
	return item, nil
}

func (s *Store) ListWarehouse(ctx context.Context, userID int64, itemType, status int32, offset, limit int) ([]WarehouseItem, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if userID <= 0 {
		return nil, fmt.Errorf("%w: user_id required", ErrInvalid)
	}
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}
	q := `SELECT id, user_id, item_type, source_type, source_request_id, source_key, pool_id, prize_index,
		box_template_id, sku_id, name, image_url, quantity, status, expires_at, opened_at, created_at
		FROM user_warehouse_items WHERE tenant_id = ? AND user_id = ?`
	args := []any{tenant, userID}
	if itemType > 0 {
		q += " AND item_type = ?"
		args = append(args, itemType)
	}
	if status > 0 {
		q += " AND status = ?"
		args = append(args, status)
	}
	q += " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	var items []WarehouseItem
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&items).Error; err != nil {
		return nil, err
	}
	return items, nil
}

func (s *Store) OpenBox(ctx context.Context, userID, boxItemID int64, requestID string) (*WarehouseItem, *WarehouseItem, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, nil, err
	}
	requestID = strings.TrimSpace(requestID)
	if userID <= 0 || boxItemID <= 0 || requestID == "" {
		return nil, nil, fmt.Errorf("%w: user_id/item_id/request_id required", ErrInvalid)
	}
	if box, item, err := s.loadOpenResult(ctx, tenant, requestID); err == nil {
		return box, item, nil
	} else if !errors.Is(err, ErrNotFound) {
		return nil, nil, err
	}
	if preview, err := s.getWarehouseItem(ctx, tenant, boxItemID, userID); err == nil {
		if preview.ExpiresAt != nil && !preview.ExpiresAt.After(time.Now()) {
			_ = s.db.WithContext(ctx).Exec(`UPDATE user_warehouse_items SET status=?, updated_at=NOW()
				WHERE tenant_id=? AND id=? AND status=?`, WarehouseStatusExpired, tenant, boxItemID, WarehouseStatusInWarehouse).Error
			return nil, nil, fmt.Errorf("%w: box expired", ErrConflict)
		}
	}

	var outBox, outItem *WarehouseItem
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		box, err := s.getWarehouseItemTx(ctx, tx, tenant, boxItemID, userID, true)
		if err != nil {
			return err
		}
		if box.ItemType != WarehouseItemBox {
			return fmt.Errorf("%w: item is not a box", ErrConflict)
		}
		if box.Status != WarehouseStatusInWarehouse {
			return fmt.Errorf("%w: box is not openable", ErrConflict)
		}
		if box.ExpiresAt != nil && !box.ExpiresAt.After(time.Now()) {
			return fmt.Errorf("%w: box expired", ErrConflict)
		}
		var template struct {
			ID             int64 `gorm:"column:id"`
			DailyOpenLimit int32 `gorm:"column:daily_open_limit"`
		}
		res := tx.Raw(`SELECT id, daily_open_limit FROM box_templates
			WHERE tenant_id = ? AND id = ? AND status = ?`,
			tenant, box.BoxTemplateID, boxTemplateEnabled).Scan(&template)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return fmt.Errorf("%w: box template not found", ErrNotFound)
		}
		if template.DailyOpenLimit > 0 {
			var openedToday int64
			if err := tx.Raw(`SELECT COUNT(*) FROM box_open_records
				WHERE tenant_id = ? AND user_id = ? AND created_at >= CURDATE()
				  AND box_item_id IN (SELECT id FROM user_warehouse_items
					WHERE tenant_id = ? AND box_template_id = ?)`,
				tenant, userID, tenant, box.BoxTemplateID).Scan(&openedToday).Error; err != nil {
				return err
			}
			if openedToday >= int64(template.DailyOpenLimit) {
				return fmt.Errorf("%w: daily open limit reached", ErrConflict)
			}
		}

		drop, err := pickBoxDrop(ctx, tx, tenant, box.BoxTemplateID)
		if err != nil {
			return err
		}
		openedAt := time.Now()
		if err := tx.Exec(`UPDATE user_warehouse_items SET status=?, opened_at=?, updated_at=NOW()
			WHERE tenant_id=? AND id=? AND status=?`,
			WarehouseStatusOpened, openedAt, tenant, box.ID, WarehouseStatusInWarehouse).Error; err != nil {
			return err
		}
		resultKey := fmt.Sprintf("box:%d:%s", box.ID, requestID)
		if err := tx.Exec(`INSERT INTO user_warehouse_items
			(tenant_id, user_id, item_type, source_type, source_request_id, source_key, pool_id, prize_index,
			 box_template_id, sku_id, name, image_url, quantity, status, created_at, updated_at)
			VALUES (?, ?, ?, 'box', ?, ?, ?, 0, 0, ?, ?, ?, 1, 1, NOW(), NOW())`,
			tenant, userID, WarehouseItemGoods, requestID, resultKey, box.PoolID, drop.SkuID, drop.Name, drop.ImageURL).Error; err != nil {
			return err
		}
		var resultItemID int64
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&resultItemID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO box_open_records
			(tenant_id, user_id, box_item_id, request_id, result_item_id, item_no, sku_id, name, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
			tenant, userID, box.ID, requestID, resultItemID, drop.ItemNo, drop.SkuID, drop.Name).Error; err != nil {
			return err
		}
		box.Status = WarehouseStatusOpened
		box.OpenedAt = &openedAt
		outBox = box
		item, err := s.getWarehouseItemTx(ctx, tx, tenant, resultItemID, userID, false)
		if err != nil {
			return err
		}
		outItem = item
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	if err := s.fillDropItems(ctx, tenant, outBox); err != nil {
		return nil, nil, err
	}
	return outBox, outItem, nil
}

func (s *Store) ListBoxOpenRecords(ctx context.Context, userID int64, offset, limit int) ([]BoxOpenRecord, error) {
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
	var records []BoxOpenRecord
	err = s.db.WithContext(ctx).Raw(`SELECT id, box_item_id, request_id, result_item_id, item_no, sku_id, name, created_at
		FROM box_open_records WHERE tenant_id = ? AND user_id = ?
		ORDER BY id DESC LIMIT ? OFFSET ?`, tenant, userID, limit, offset).Scan(&records).Error
	return records, err
}

func (s *Store) loadOpenResult(ctx context.Context, tenant int64, requestID string) (*WarehouseItem, *WarehouseItem, error) {
	var record BoxOpenRecord
	res := s.db.WithContext(ctx).Raw(`SELECT id, box_item_id, request_id, result_item_id, item_no, sku_id, name, created_at
		FROM box_open_records WHERE tenant_id = ? AND request_id = ?`, tenant, requestID).Scan(&record)
	if res.Error != nil {
		return nil, nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, nil, ErrNotFound
	}
	box, err := s.getWarehouseItem(ctx, tenant, record.BoxItemID, 0)
	if err != nil {
		return nil, nil, err
	}
	item, err := s.getWarehouseItem(ctx, tenant, record.ResultItemID, 0)
	if err != nil {
		return nil, nil, err
	}
	if err := s.fillDropItems(ctx, tenant, box); err != nil {
		return nil, nil, err
	}
	return box, item, nil
}

func (s *Store) getWarehouseItem(ctx context.Context, tenant, itemID, userID int64) (*WarehouseItem, error) {
	return s.getWarehouseItemTx(ctx, s.db, tenant, itemID, userID, false)
}

func (s *Store) getWarehouseItemBySource(ctx context.Context, tenant int64, sourceKey string) (*WarehouseItem, error) {
	var item WarehouseItem
	res := s.db.WithContext(ctx).Raw(`SELECT id, user_id, item_type, source_type, source_request_id, source_key,
		pool_id, prize_index, box_template_id, sku_id, name, image_url, quantity, status, expires_at, opened_at, created_at
		FROM user_warehouse_items WHERE tenant_id = ? AND source_key = ?`, tenant, sourceKey).Scan(&item)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &item, nil
}

func (s *Store) getWarehouseItemTx(ctx context.Context, tx *gorm.DB, tenant, itemID, userID int64, forUpdate bool) (*WarehouseItem, error) {
	q := `SELECT id, user_id, item_type, source_type, source_request_id, source_key,
		pool_id, prize_index, box_template_id, sku_id, name, image_url, quantity, status, expires_at, opened_at, created_at
		FROM user_warehouse_items WHERE tenant_id = ? AND id = ?`
	args := []any{tenant, itemID}
	if userID > 0 {
		q += " AND user_id = ?"
		args = append(args, userID)
	}
	if forUpdate {
		q += " FOR UPDATE"
	}
	var item WarehouseItem
	res := tx.WithContext(ctx).Raw(q, args...).Scan(&item)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &item, nil
}

func (s *Store) fillDropItems(ctx context.Context, tenant int64, item *WarehouseItem) error {
	if item == nil || item.ItemType != WarehouseItemBox || item.BoxTemplateID <= 0 {
		return nil
	}
	var drops []BoxDropItem
	if err := s.db.WithContext(ctx).Raw(`SELECT item_no, sku_id, name, image_url, weight, quantity, remaining
		FROM box_drop_items WHERE tenant_id = ? AND template_id = ? ORDER BY item_no`,
		tenant, item.BoxTemplateID).Scan(&drops).Error; err != nil {
		return err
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
	item.DropItems = drops
	return nil
}

func (s *Store) ExpireWarehouseBoxes(ctx context.Context, limit int) (int64, error) {
	if limit <= 0 || limit > 1000 {
		limit = 200
	}
	res := s.db.WithContext(ctx).Exec(`UPDATE user_warehouse_items
		SET status = ?, updated_at = NOW()
		WHERE item_type = ? AND status = ? AND expires_at IS NOT NULL AND expires_at < ?
		LIMIT ?`, WarehouseStatusExpired, WarehouseItemBox, WarehouseStatusInWarehouse, time.Now(), limit)
	return res.RowsAffected, res.Error
}

func pickBoxDrop(ctx context.Context, tx *gorm.DB, tenant, templateID int64) (*BoxDropItem, error) {
	var drops []BoxDropItem
	if err := tx.WithContext(ctx).Raw(`SELECT item_no, sku_id, name, image_url, weight, quantity, remaining
		FROM box_drop_items WHERE tenant_id = ? AND template_id = ? ORDER BY item_no`,
		tenant, templateID).Scan(&drops).Error; err != nil {
		return nil, err
	}
	for attempt := 0; attempt <= len(drops)+5; attempt++ {
		var total int64
		for _, d := range drops {
			if d.Weight > 0 && (d.Quantity < 0 || d.Remaining > 0) {
				total += int64(d.Weight)
			}
		}
		if total <= 0 {
			return nil, ErrPrizeExhausted
		}
		r := rand.Int64N(total)
		idx := -1
		for i := range drops {
			d := &drops[i]
			if d.Weight <= 0 || (d.Quantity >= 0 && d.Remaining <= 0) {
				continue
			}
			if r < int64(d.Weight) {
				idx = i
				break
			}
			r -= int64(d.Weight)
		}
		if idx < 0 {
			return nil, ErrPrizeExhausted
		}
		selected := drops[idx]
		if selected.Quantity < 0 {
			return &selected, nil
		}
		res := tx.WithContext(ctx).Exec(`UPDATE box_drop_items SET remaining = remaining - 1
			WHERE tenant_id = ? AND template_id = ? AND item_no = ? AND remaining > 0`,
			tenant, templateID, selected.ItemNo)
		if res.Error != nil {
			return nil, res.Error
		}
		if res.RowsAffected == 1 {
			selected.Remaining--
			return &selected, nil
		}
		drops = append(drops[:idx], drops[idx+1:]...)
	}
	return nil, ErrPrizeExhausted
}
