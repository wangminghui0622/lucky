package logic

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/redis/go-redis/v9"
	"github.com/zeromicro/go-zero/core/logx"
)

const (
	boxRevenueCachePrefix        = "ops:box-revenue:v1:"
	boxRevenueRedisTTL           = 60 * time.Minute
	boxRevenueRefreshInterval    = 30 * time.Minute
	boxRevenueWarmFallbackTenant = uint64(1)
)

// StartBoxRevenueCacheWarmer 定时把赏箱营收聚合结果刷新到 Redis。
// 管理端报表只读取 Redis；冷启动缓存缺失时才回源数据库。
func StartBoxRevenueCacheWarmer(ctx context.Context, svcCtx *svc.ServiceContext) {
	go func() {
		warm := func() {
			for _, tenant := range boxRevenueTenants(ctx, svcCtx) {
				rows, err := loadBoxRevenueRows(ctx, svcCtx.DB, tenant, "")
				if err != nil {
					logx.WithContext(ctx).Errorf("box revenue warmer tenant=%d: %v", tenant, err)
					continue
				}
				setBoxRevenueRedis(ctx, svcCtx, boxRevenueCacheKey(tenant), rows)
				logx.WithContext(ctx).Infof("box revenue cache refreshed tenant=%d rows=%d", tenant, len(rows))
			}
		}
		warm()
		ticker := time.NewTicker(boxRevenueRefreshInterval)
		defer ticker.Stop()
		for {
			select {
			case <-ctx.Done():
				return
			case <-ticker.C:
				warm()
			}
		}
	}()
}

func loadBoxRevenueRowsFromCache(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64) ([]*ops.BoxRevenueRow, error) {
	key := boxRevenueCacheKey(tenant)
	if rows, ok := getBoxRevenueRedis(ctx, svcCtx, key); ok {
		return rows, nil
	}
	// 冷启动或缓存异常时回源一次，并写入缓存等待定时任务刷新。
	rows, err := loadBoxRevenueRows(ctx, svcCtx.DB, tenant, "")
	if err != nil {
		return nil, err
	}
	setBoxRevenueRedis(ctx, svcCtx, key, rows)
	return rows, nil
}

func boxRevenueCacheKey(tenant uint64) string {
	return fmt.Sprintf("%s%d:all", boxRevenueCachePrefix, tenant)
}

func boxRevenueTenants(ctx context.Context, svcCtx *svc.ServiceContext) []uint64 {
	tables := []string{
		"gacha_play.gashapon_pools",
		"gacha_play.infinite_pools",
		"gacha_play.match_pools",
	}
	seen := make(map[uint64]struct{})
	for _, table := range tables {
		var tenants []uint64
		if err := svcCtx.DB.WithContext(ctx).Table(table).Distinct("tenant_id").Pluck("tenant_id", &tenants).Error; err != nil {
			logx.WithContext(ctx).Errorf("box revenue tenant scan %s: %v", table, err)
			continue
		}
		for _, tenant := range tenants {
			if tenant > 0 {
				seen[tenant] = struct{}{}
			}
		}
	}
	if len(seen) == 0 {
		seen[boxRevenueWarmFallbackTenant] = struct{}{}
	}
	out := make([]uint64, 0, len(seen))
	for tenant := range seen {
		out = append(out, tenant)
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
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
