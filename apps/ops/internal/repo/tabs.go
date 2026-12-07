package repo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type TabItem struct {
	Path     string `json:"path"`
	TitleKey string `json:"titleKey"`
}

type TabRecord struct {
	Tabs       []TabItem
	ActivePath string
}

type consoleUserTabsRow struct {
	TenantId   uint64    `gorm:"column:tenant_id;primaryKey"`
	AccountId  uint64    `gorm:"column:account_id;primaryKey"`
	TabsJson   string    `gorm:"column:tabs_json"`
	ActivePath string    `gorm:"column:active_path"`
	CreatedAt  time.Time `gorm:"column:created_at"`
	UpdatedAt  time.Time `gorm:"column:updated_at"`
}

func (consoleUserTabsRow) TableName() string {
	return "console_user_tabs"
}

type TabStore struct {
	db *gorm.DB
}

func NewTabStore(db *gorm.DB) *TabStore {
	return &TabStore{db: db}
}

func (s *TabStore) Get(ctx context.Context, tenantID, accountID uint64) (*TabRecord, error) {
	var row consoleUserTabsRow
	err := s.db.WithContext(ctx).
		Where("`tenant_id` = ? AND `account_id` = ?", tenantID, accountID).
		Take(&row).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	record := &TabRecord{ActivePath: row.ActivePath, Tabs: []TabItem{}}
	if row.TabsJson != "" {
		if err = json.Unmarshal([]byte(row.TabsJson), &record.Tabs); err != nil {
			return nil, fmt.Errorf("decode console_user_tabs: %w", err)
		}
	}
	if record.Tabs == nil {
		record.Tabs = []TabItem{}
	}
	return record, nil
}

func (s *TabStore) Put(ctx context.Context, tenantID, accountID uint64, record *TabRecord) error {
	if record == nil {
		record = &TabRecord{}
	}
	tabs := record.Tabs
	if tabs == nil {
		tabs = []TabItem{}
	}
	blob, err := json.Marshal(tabs)
	if err != nil {
		return fmt.Errorf("encode console_user_tabs: %w", err)
	}
	return s.db.WithContext(ctx).Table("console_user_tabs").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
			"tabs_json":   gorm.Expr("VALUES(tabs_json)"),
			"active_path": gorm.Expr("VALUES(active_path)"),
			"updated_at":  gorm.Expr("CURRENT_TIMESTAMP"),
		})}).
		Create(map[string]any{
			"tenant_id": tenantID, "account_id": accountID, "tabs_json": string(blob),
			"active_path": record.ActivePath, "created_at": gorm.Expr("CURRENT_TIMESTAMP"),
			"updated_at": gorm.Expr("CURRENT_TIMESTAMP"),
		}).Error
}
