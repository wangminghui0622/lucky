package logic

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/pkg/utils/tenantctx"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type collectionSetRow struct {
	ID             int64     `gorm:"column:id;primaryKey"`
	TenantID       int64     `gorm:"column:tenant_id"`
	Code           string    `gorm:"column:code"`
	Name           string    `gorm:"column:name"`
	Version        int64     `gorm:"column:version"`
	Status         int64     `gorm:"column:status"`
	AccumulateType int64     `gorm:"column:accumulate_type"`
	CycleType      int64     `gorm:"column:cycle_type"`
	Sort           int64     `gorm:"column:sort"`
	ConfigJSON     string    `gorm:"column:config_json"`
	StartAt        string    `gorm:"column:start_at"`
	EndAt          string    `gorm:"column:end_at"`
	CreatedAt      time.Time `gorm:"column:created_at"`
	UpdatedAt      time.Time `gorm:"column:updated_at"`
}

func (collectionSetRow) TableName() string { return "collection_sets" }

type collectionConfig struct {
	Participants  int64 `json:"participants"`
	Completed     int64 `json:"completed"`
	Claims        int64 `json:"claims"`
	PendingClaims int64 `json:"pendingClaims"`
	Rewards       []struct {
		Name    string `json:"name"`
		Stock   int64  `json:"stock"`
		Claimed int64  `json:"claimed"`
	} `json:"rewards"`
}

func collectionTenant(ctx context.Context) (int64, error) {
	tenant, err := tenantctx.FromContext(ctx)
	if err != nil {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return tenant, nil
}

func collectionView(row *collectionSetRow) *gacha.CollectionSet {
	if row == nil {
		return nil
	}
	return &gacha.CollectionSet{
		Id: row.ID, Code: row.Code, Name: row.Name, Version: row.Version, Status: row.Status,
		AccumulateType: row.AccumulateType, CycleType: row.CycleType, Sort: row.Sort,
		ConfigJson: row.ConfigJSON, StartAt: row.StartAt, EndAt: row.EndAt,
		CreatedAt: collectionTime(row.CreatedAt), UpdatedAt: collectionTime(row.UpdatedAt),
	}
}

func collectionTime(t time.Time) string {
	if t.IsZero() {
		return ""
	}
	return t.Format("2006-01-02 15:04:05")
}

func validateCollectionSet(code, name string, accumulateType, cycleType, statusValue int64, configJSON string) error {
	if strings.TrimSpace(code) == "" {
		return status.Error(codes.InvalidArgument, "集合编码必填")
	}
	if strings.TrimSpace(name) == "" {
		return status.Error(codes.InvalidArgument, "集合名称必填")
	}
	if accumulateType != collectionAccumulatePermanent && accumulateType != collectionAccumulateTimed {
		return status.Error(codes.InvalidArgument, "累计类型只能是 1 或 2")
	}
	if cycleType < -1 {
		return status.Error(codes.InvalidArgument, "循环轮数非法")
	}
	if statusValue != collectionSetActive && statusValue != collectionSetFinished && statusValue != collectionSetOffline {
		return status.Error(codes.InvalidArgument, "状态只能是 1/2/3")
	}
	if config := strings.TrimSpace(configJSON); config != "" && !json.Valid([]byte(config)) {
		return status.Error(codes.InvalidArgument, "配置不是合法 JSON")
	}
	return nil
}

func findCollectionSet(ctx context.Context, db *gorm.DB, tenant, id int64) (*collectionSetRow, error) {
	var row collectionSetRow
	if err := db.WithContext(ctx).Where("tenant_id = ? AND id = ?", tenant, id).First(&row).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, status.Error(codes.NotFound, "图鉴集合不存在")
		}
		return nil, status.Error(codes.Internal, "读取图鉴集合失败")
	}
	return &row, nil
}
