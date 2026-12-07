package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	boxRevenueCachePrefix = "ops:box-revenue:v1:"
	boxRevenueRedisTTL    = time.Minute
	boxRevenueLocalTTL    = 5 * time.Second
)

type boxRevenueLocalEntry struct {
	rows      []*ops.BoxRevenueRow
	expiresAt time.Time
}

var (
	boxRevenueLocalMu sync.RWMutex
	boxRevenueLocal   = map[string]boxRevenueLocalEntry{}
	boxRevenueLocks   sync.Map
)

func loadBoxRevenueRowsCached(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, project string) ([]*ops.BoxRevenueRow, error) {
	key := boxRevenueCacheKey(tenant, project)
	if rows, ok := getBoxRevenueLocal(key); ok {
		return rows, nil
	}
	if rows, ok := getBoxRevenueRedis(ctx, svcCtx, key); ok {
		setBoxRevenueLocal(key, rows)
		return rows, nil
	}

	lockValue, _ := boxRevenueLocks.LoadOrStore(key, &sync.Mutex{})
	lock := lockValue.(*sync.Mutex)
	lock.Lock()
	defer lock.Unlock()

	if rows, ok := getBoxRevenueLocal(key); ok {
		return rows, nil
	}
	if rows, ok := getBoxRevenueRedis(ctx, svcCtx, key); ok {
		setBoxRevenueLocal(key, rows)
		return rows, nil
	}

	rows, err := loadBoxRevenueRows(ctx, svcCtx.DB, tenant, project)
	if err != nil {
		return nil, err
	}
	setBoxRevenueLocal(key, rows)
	setBoxRevenueRedis(ctx, svcCtx, key, rows)
	return rows, nil
}

func boxRevenueCacheKey(tenant uint64, project string) string {
	if project == "" {
		project = "all"
	}
	return fmt.Sprintf("%s%d:%s", boxRevenueCachePrefix, tenant, project)
}

func getBoxRevenueLocal(key string) ([]*ops.BoxRevenueRow, bool) {
	boxRevenueLocalMu.RLock()
	entry, ok := boxRevenueLocal[key]
	boxRevenueLocalMu.RUnlock()
	if !ok || time.Now().After(entry.expiresAt) {
		return nil, false
	}
	return entry.rows, true
}

func setBoxRevenueLocal(key string, rows []*ops.BoxRevenueRow) {
	boxRevenueLocalMu.Lock()
	boxRevenueLocal[key] = boxRevenueLocalEntry{rows: rows, expiresAt: time.Now().Add(boxRevenueLocalTTL)}
	boxRevenueLocalMu.Unlock()
}

func getBoxRevenueRedis(ctx context.Context, svcCtx *svc.ServiceContext, key string) ([]*ops.BoxRevenueRow, bool) {
	if svcCtx.Redis == nil {
		return nil, false
	}
	raw, err := svcCtx.Redis.Get(ctx, key).Bytes()
	if errors.Is(err, redis.Nil) {
		return nil, false
	}
	if err != nil {
		logx.WithContext(ctx).Errorf("box revenue cache get: %v", err)
		return nil, false
	}
	var rows []*ops.BoxRevenueRow
	if err := json.Unmarshal(raw, &rows); err != nil {
		logx.WithContext(ctx).Errorf("box revenue cache decode: %v", err)
		_ = svcCtx.Redis.Del(ctx, key).Err()
		return nil, false
	}
	return rows, true
}

func setBoxRevenueRedis(ctx context.Context, svcCtx *svc.ServiceContext, key string, rows []*ops.BoxRevenueRow) {
	if svcCtx.Redis == nil {
		return
	}
	raw, err := json.Marshal(rows)
	if err != nil {
		logx.WithContext(ctx).Errorf("box revenue cache encode: %v", err)
		return
	}
	if err := svcCtx.Redis.Set(ctx, key, raw, boxRevenueRedisTTL).Err(); err != nil {
		logx.WithContext(ctx).Errorf("box revenue cache set: %v", err)
	}
}
