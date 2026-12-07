package logic

import (
	"context"
	"encoding/json"
	"sort"
	"strconv"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GetBoxRevenueReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetBoxRevenueReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetBoxRevenueReportLogic {
	return &GetBoxRevenueReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type boxRevenuePoolRow struct {
	PoolID                 int64  `gorm:"column:pool_id"`
	ProjectName            string `gorm:"column:project_name"`
	Status                 int32  `gorm:"column:status"`
	TotalTickets           int64  `gorm:"column:total_tickets"`
	UnitPriceFen           int64  `gorm:"column:unit_price_fen"`
	DrawCount              int64  `gorm:"column:draw_count"`
	TotalConsumptionFen    int64  `gorm:"column:total_consumption_fen"`
	IssuedCostFen          int64  `gorm:"column:issued_cost_fen"`
	RemainingCostFen       int64  `gorm:"column:remaining_cost_fen"`
	RemainingRetailFen     int64  `gorm:"column:remaining_retail_fen"`
	RemainingNormalCostFen int64  `gorm:"column:remaining_normal_cost_fen"`
	SPRemaining            int64  `gorm:"column:sp_remaining"`
	ConfigJSON             string `gorm:"column:config_json"`
}

func (l *GetBoxRevenueReportLogic) GetBoxRevenueReport(in *ops.BoxRevenueReportRequest) (*ops.BoxRevenueReportReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	project := strings.ToLower(strings.TrimSpace(in.Project))
	switch project {
	case "", "gashapon", "infinite", "match":
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid project")
	}
	if in.DrawRatioMinBps < 0 || in.DrawRatioMaxBps < 0 ||
		in.RevenueRateMinBps < 0 || in.RevenueRateMaxBps < 0 {
		return nil, status.Error(codes.InvalidArgument, "ratio must be >= 0")
	}
	if in.DrawRatioMaxBps > 0 && in.DrawRatioMinBps > in.DrawRatioMaxBps {
		return nil, status.Error(codes.InvalidArgument, "invalid draw ratio range")
	}
	if in.RevenueMaxFen != 0 && in.RevenueMinFen > in.RevenueMaxFen {
		return nil, status.Error(codes.InvalidArgument, "invalid revenue range")
	}
	if in.RevenueRateMaxBps > 0 && in.RevenueRateMinBps > in.RevenueRateMaxBps {
		return nil, status.Error(codes.InvalidArgument, "invalid revenue rate range")
	}

	tenant := authzTenant(l.ctx)
	rows, err := loadBoxRevenueRowsFromCache(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}

	keyword := strings.ToLower(strings.TrimSpace(in.Keyword))
	filtered := make([]*ops.BoxRevenueRow, 0, len(rows))
	for _, row := range rows {
		if project != "" && row.Project != project {
			continue
		}
		if keyword != "" && !strings.Contains(strings.ToLower(row.ProjectName), keyword) {
			continue
		}
		if in.ExcludeWelfare && row.Welfare {
			continue
		}
		if in.DrawRatioMinBps > 0 && row.DrawRatioBps < in.DrawRatioMinBps {
			continue
		}
		if in.DrawRatioMaxBps > 0 && row.DrawRatioBps > in.DrawRatioMaxBps {
			continue
		}
		if in.RevenueMinFen != 0 && row.RevenueFen < in.RevenueMinFen {
			continue
		}
		if in.RevenueMaxFen != 0 && row.RevenueFen > in.RevenueMaxFen {
			continue
		}
		if in.RevenueRateMinBps != 0 && row.RevenueRateBps < in.RevenueRateMinBps {
			continue
		}
		if in.RevenueRateMaxBps != 0 && row.RevenueRateBps > in.RevenueRateMaxBps {
			continue
		}
		filtered = append(filtered, row)
	}

	sort.Slice(filtered, func(i, j int) bool {
		left, right := filtered[i], filtered[j]
		if left.Project != right.Project {
			return boxRevenueProjectRank(left.Project) < boxRevenueProjectRank(right.Project)
		}
		leftID, _ := strconv.ParseInt(left.PoolId, 10, 64)
		rightID, _ := strconv.ParseInt(right.PoolId, 10, 64)
		return leftID > rightID
	})

	summary := &ops.BoxRevenueSummary{Total: uint64(len(filtered))}
	for _, row := range filtered {
		summary.DrawCount += row.DrawCount
		summary.TotalConsumptionFen += row.TotalConsumptionFen
		summary.PendingConsumptionFen += row.PendingConsumptionFen
		summary.IssuedCostFen += row.IssuedCostFen
		summary.RemainingCostFen += row.RemainingCostFen
		summary.RevenueFen += row.RevenueFen
	}
	if summary.TotalConsumptionFen != 0 {
		summary.RevenueRateBps = summary.RevenueFen * 10000 / summary.TotalConsumptionFen
	}

	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 50
	}
	if pageSize > 500 {
		pageSize = 500
	}
	start := (page - 1) * pageSize
	if start > len(filtered) {
		start = len(filtered)
	}
	end := start + pageSize
	if end > len(filtered) {
		end = len(filtered)
	}
	return &ops.BoxRevenueReportReply{Rows: filtered[start:end], Summary: summary}, nil
}

func loadBoxRevenueRows(ctx context.Context, db *gorm.DB, tenant uint64, project string) ([]*ops.BoxRevenueRow, error) {
	out := make([]*ops.BoxRevenueRow, 0)
	if project == "" || project == "gashapon" {
		var rows []boxRevenuePoolRow
		if err := db.WithContext(ctx).Raw(gashaponBoxRevenueSQL, tenant, tenant, tenant, tenant, tenant, tenant).Scan(&rows).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		out = append(out, buildBoxRevenueRows("gashapon", rows)...)
	}
	if project == "" || project == "infinite" {
		var rows []boxRevenuePoolRow
		if err := db.WithContext(ctx).Raw(infiniteBoxRevenueSQL, tenant, tenant, tenant, tenant, tenant).Scan(&rows).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		out = append(out, buildBoxRevenueRows("infinite", rows)...)
	}
	if project == "" || project == "match" {
		var rows []boxRevenuePoolRow
		if err := db.WithContext(ctx).Raw(matchBoxRevenueSQL, tenant, tenant, tenant, tenant, tenant).Scan(&rows).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		out = append(out, buildBoxRevenueRows("match", rows)...)
	}
	return out, nil
}

func buildBoxRevenueRows(project string, rows []boxRevenuePoolRow) []*ops.BoxRevenueRow {
	out := make([]*ops.BoxRevenueRow, 0, len(rows))
	for _, row := range rows {
		drawCount := row.DrawCount
		if row.TotalTickets > 0 && drawCount > row.TotalTickets {
			drawCount = row.TotalTickets
		}
		var drawRatioBps int64
		if row.TotalTickets > 0 {
			drawRatioBps = drawCount * 10000 / row.TotalTickets
		}
		var pendingConsumptionFen int64
		if project == "gashapon" {
			remaining := row.TotalTickets - drawCount
			if remaining > 0 {
				pendingConsumptionFen = remaining * row.UnitPriceFen
			}
		}
		revenueFen := row.TotalConsumptionFen - row.IssuedCostFen
		var revenueRateBps int64
		if row.TotalConsumptionFen != 0 {
			revenueRateBps = revenueFen * 10000 / row.TotalConsumptionFen
		}
		var issuedBoxUnitFen, remainingBoxUnitFen int64
		if drawCount > 0 {
			issuedBoxUnitFen = row.IssuedCostFen / drawCount
		}
		if project == "gashapon" {
			if remainingTickets := row.TotalTickets - drawCount; remainingTickets > 0 {
				remainingBoxUnitFen = row.RemainingCostFen / remainingTickets
			}
		}
		remainingRetailFen := row.RemainingRetailFen
		if remainingRetailFen == 0 {
			remainingRetailFen = row.RemainingNormalCostFen
		}
		out = append(out, &ops.BoxRevenueRow{
			PoolId:                strconv.FormatInt(row.PoolID, 10),
			Project:               project,
			ProjectName:           row.ProjectName,
			DrawCount:             drawCount,
			TotalTickets:          row.TotalTickets,
			DrawRatioBps:          drawRatioBps,
			UnitPriceFen:          row.UnitPriceFen,
			TotalConsumptionFen:   row.TotalConsumptionFen,
			PendingConsumptionFen: pendingConsumptionFen,
			IssuedCostFen:         row.IssuedCostFen,
			RemainingCostFen:      row.RemainingCostFen,
			RevenueFen:            revenueFen,
			RevenueRateBps:        revenueRateBps,
			Welfare:               boxRevenueWelfare(row.ConfigJSON),
			DiscountPriceFen:      boxRevenueDiscountPrice(row.ConfigJSON, row.UnitPriceFen),
			IssuedBoxUnitFen:      issuedBoxUnitFen,
			RemainingBoxUnitFen:   remainingBoxUnitFen,
			IssuedBoxValueFen:     row.IssuedCostFen,
			RemainingBoxValueFen:  row.RemainingCostFen,
			RemainingRetailFen:    remainingRetailFen,
			SpRemaining:           row.SPRemaining,
		})
	}
	return out
}

func boxRevenueProjectRank(project string) int {
	switch project {
	case "gashapon":
		return 0
	case "infinite":
		return 1
	case "match":
		return 2
	default:
		return 3
	}
}

func boxRevenueDiscountPrice(raw string, unitPriceFen int64) int64 {
	if strings.TrimSpace(raw) == "" || unitPriceFen <= 0 {
		return 0
	}
	var config struct {
		Discount float64 `json:"discount"`
	}
	if json.Unmarshal([]byte(raw), &config) != nil {
		return 0
	}
	if config.Discount <= 0 || config.Discount >= 100 {
		return 0
	}
	discountBps := int64(config.Discount * 100)
	return unitPriceFen * discountBps / 10000
}

func boxRevenueWelfare(raw string) bool {
	if strings.TrimSpace(raw) == "" {
		return false
	}
	var config struct {
		IsWelfare bool     `json:"isWelfare"`
		Tags      []string `json:"tags"`
	}
	if json.Unmarshal([]byte(raw), &config) != nil {
		return false
	}
	if config.IsWelfare {
		return true
	}
	for _, tag := range config.Tags {
		if tag == "福利" {
			return true
		}
	}
	return false
}

const gashaponBoxRevenueSQL = `
SELECT
  p.id AS pool_id,
  p.name AS project_name,
  p.status AS status,
  p.total_tickets AS total_tickets,
  p.price_fen AS unit_price_fen,
  p.config_json AS config_json,
  COALESCE(pub.draw_count, 0) AS draw_count,
  COALESCE(cons.total_consumption_fen, 0) AS total_consumption_fen,
  COALESCE(issued.issued_cost_fen, 0) AS issued_cost_fen,
  COALESCE(rem.remaining_cost_fen, 0) AS remaining_cost_fen,
  COALESCE(rem.remaining_retail_fen, 0) AS remaining_retail_fen,
  COALESCE(rem.remaining_normal_cost_fen, 0) AS remaining_normal_cost_fen,
  COALESCE(rem.sp_remaining, 0) AS sp_remaining
FROM gacha_play.gashapon_pools p
LEFT JOIN (
  SELECT pool_id, SUM(count) AS draw_count
  FROM gacha_play.gashapon_participations
  WHERE tenant_id = ?
  GROUP BY pool_id
) pub ON pub.pool_id = p.id
LEFT JOIN (
  SELECT pool_id, SUM(amount_fen) AS total_consumption_fen
  FROM gacha_trade.orders
  WHERE tenant_id = ? AND mode = 1 AND payment_status = 2 AND order_status IN (3, 4, 5)
  GROUP BY pool_id
) cons ON cons.pool_id = p.id
LEFT JOIN (
  SELECT a.pool_id,
    SUM(CASE
      WHEN a.prize_kind = 1 THEN a.cash_fen
      WHEN a.sku_id > 0 THEN COALESCE(prod.cost_amount_minor, 0)
      ELSE 0
    END) AS issued_cost_fen
  FROM gacha_play.gashapon_awards a
  LEFT JOIN gacha_catalog.products prod
    ON prod.tenant_id = a.tenant_id AND prod.id = a.sku_id
  WHERE a.tenant_id = ?
  GROUP BY a.pool_id
) issued ON issued.pool_id = p.id
LEFT JOIN (
  SELECT x.pool_id,
    SUM(x.remaining_count * x.unit_cost_fen) AS remaining_cost_fen,
    SUM(x.remaining_count * x.retail_fen) AS remaining_retail_fen,
    SUM(CASE WHEN x.special_kind = 0 THEN x.remaining_count * x.unit_cost_fen ELSE 0 END) AS remaining_normal_cost_fen,
    SUM(CASE WHEN x.special_kind <> 0 THEN x.remaining_count ELSE 0 END) AS sp_remaining
  FROM (
    SELECT pz.pool_id,
      pz.special_kind AS special_kind,
      CASE WHEN pz.special_kind = 0 THEN COALESCE(pc.remaining, 0) ELSE pz.remaining END AS remaining_count,
      CASE
        WHEN pz.prize_kind = 1 THEN pz.cash_fen
        WHEN pz.sku_id > 0 THEN COALESCE(prod2.cost_amount_minor, 0)
        ELSE 0
      END AS unit_cost_fen,
      CASE
        WHEN pz.prize_kind = 1 THEN pz.cash_fen
        WHEN pz.sku_id > 0 THEN COALESCE((
          SELECT MAX(s.sale_amount_minor) FROM gacha_catalog.skus s
          WHERE s.tenant_id = pz.tenant_id AND s.product_id = pz.sku_id AND s.status = 2
        ), 0)
        ELSE 0
      END AS retail_fen
    FROM gacha_play.gashapon_prizes pz
    LEFT JOIN (
      SELECT pool_id, prize_index, SUM(remaining) AS remaining
      FROM gacha_play.gashapon_prize_counters
      WHERE tenant_id = ?
      GROUP BY pool_id, prize_index
    ) pc ON pc.pool_id = pz.pool_id AND pc.prize_index = pz.prize_index
    LEFT JOIN gacha_catalog.products prod2
      ON prod2.tenant_id = pz.tenant_id AND prod2.id = pz.sku_id
    WHERE pz.tenant_id = ?
  ) x
  GROUP BY x.pool_id
) rem ON rem.pool_id = p.id
WHERE p.tenant_id = ? AND p.status <> 4
ORDER BY p.id DESC`

const infiniteBoxRevenueSQL = `
SELECT
  p.id AS pool_id,
  p.name AS project_name,
  p.status AS status,
  0 AS total_tickets,
  p.price_fen AS unit_price_fen,
  p.config_json AS config_json,
  COALESCE(rec.draw_count, 0) AS draw_count,
  COALESCE(cons.total_consumption_fen, 0) AS total_consumption_fen,
  COALESCE(issued.issued_cost_fen, 0) AS issued_cost_fen,
  COALESCE(rem.remaining_cost_fen, 0) AS remaining_cost_fen,
  COALESCE(rem.remaining_retail_fen, 0) AS remaining_retail_fen,
  COALESCE(rem.remaining_normal_cost_fen, 0) AS remaining_normal_cost_fen,
  0 AS sp_remaining
FROM gacha_play.infinite_pools p
LEFT JOIN (
  SELECT pool_id, SUM(count) AS draw_count
  FROM gacha_play.infinite_records
  WHERE tenant_id = ?
  GROUP BY pool_id
) rec ON rec.pool_id = p.id
LEFT JOIN (
  SELECT pool_id, SUM(amount_fen) AS total_consumption_fen
  FROM gacha_trade.orders
  WHERE tenant_id = ? AND mode = 2 AND payment_status = 2 AND order_status IN (3, 4, 5)
  GROUP BY pool_id
) cons ON cons.pool_id = p.id
LEFT JOIN (
  SELECT a.pool_id,
    SUM(CASE
      WHEN a.prize_kind = 1 THEN a.cash_fen
      WHEN a.sku_id > 0 THEN COALESCE(prod.cost_amount_minor, 0)
      ELSE 0
    END) AS issued_cost_fen
  FROM gacha_play.infinite_awards a
  LEFT JOIN gacha_catalog.products prod
    ON prod.tenant_id = a.tenant_id AND prod.id = a.sku_id
  WHERE a.tenant_id = ?
  GROUP BY a.pool_id
) issued ON issued.pool_id = p.id
LEFT JOIN (
  SELECT pz.pool_id,
    SUM(pz.remaining * CASE
      WHEN pz.prize_kind = 1 THEN pz.cash_fen
      WHEN pz.sku_id > 0 THEN COALESCE(prod2.cost_amount_minor, 0)
      ELSE 0
    END) AS remaining_cost_fen,
    SUM(pz.remaining * CASE
      WHEN pz.prize_kind = 1 THEN pz.cash_fen
      WHEN pz.sku_id > 0 THEN COALESCE((
        SELECT MAX(s.sale_amount_minor) FROM gacha_catalog.skus s
        WHERE s.tenant_id = pz.tenant_id AND s.product_id = pz.sku_id AND s.status = 2
      ), 0)
      ELSE 0
    END) AS remaining_retail_fen,
    SUM(pz.remaining * CASE
      WHEN pz.prize_kind = 1 THEN pz.cash_fen
      WHEN pz.sku_id > 0 THEN COALESCE(prod2.cost_amount_minor, 0)
      ELSE 0
    END) AS remaining_normal_cost_fen,
    0 AS sp_remaining
  FROM gacha_play.infinite_prizes pz
  LEFT JOIN gacha_catalog.products prod2
    ON prod2.tenant_id = pz.tenant_id AND prod2.id = pz.sku_id
  WHERE pz.tenant_id = ?
  GROUP BY pz.pool_id
) rem ON rem.pool_id = p.id
WHERE p.tenant_id = ? AND p.status <> 3
ORDER BY p.id DESC`

const matchBoxRevenueSQL = `
SELECT
  p.id AS pool_id,
  p.name AS project_name,
  p.status AS status,
  0 AS total_tickets,
  p.price_fen AS unit_price_fen,
  p.config_json AS config_json,
  COALESCE(rec.draw_count, 0) AS draw_count,
  COALESCE(cons.total_consumption_fen, 0) AS total_consumption_fen,
  COALESCE(issued.issued_cost_fen, 0) AS issued_cost_fen,
  COALESCE(rem.remaining_cost_fen, 0) AS remaining_cost_fen,
  COALESCE(rem.remaining_retail_fen, 0) AS remaining_retail_fen,
  COALESCE(rem.remaining_normal_cost_fen, 0) AS remaining_normal_cost_fen,
  0 AS sp_remaining
FROM gacha_play.match_pools p
LEFT JOIN (
  SELECT pool_id, SUM(purchased_rounds) AS draw_count
  FROM gacha_play.match_sessions
  WHERE tenant_id = ?
  GROUP BY pool_id
) rec ON rec.pool_id = p.id
LEFT JOIN (
  SELECT pool_id, SUM(amount_fen) AS total_consumption_fen
  FROM gacha_trade.orders
  WHERE tenant_id = ? AND mode = 3 AND payment_status = 2 AND order_status IN (3, 4, 5)
  GROUP BY pool_id
) cons ON cons.pool_id = p.id
LEFT JOIN (
  SELECT a.pool_id,
    SUM(CASE
      WHEN a.prize_kind = 1 THEN a.cash_fen
      WHEN a.sku_id > 0 THEN COALESCE(prod.cost_amount_minor, 0)
      ELSE 0
    END) AS issued_cost_fen
  FROM gacha_play.match_awards a
  LEFT JOIN gacha_catalog.products prod
    ON prod.tenant_id = a.tenant_id AND prod.id = a.sku_id
  WHERE a.tenant_id = ?
  GROUP BY a.pool_id
) issued ON issued.pool_id = p.id
LEFT JOIN (
  SELECT pz.pool_id,
    SUM(pz.remaining * CASE
      WHEN pz.prize_kind = 1 THEN pz.cash_fen
      WHEN pz.sku_id > 0 THEN COALESCE(prod2.cost_amount_minor, 0)
      ELSE 0
    END) AS remaining_cost_fen,
    SUM(pz.remaining * CASE
      WHEN pz.prize_kind = 1 THEN pz.cash_fen
      WHEN pz.sku_id > 0 THEN COALESCE((
        SELECT MAX(s.sale_amount_minor) FROM gacha_catalog.skus s
        WHERE s.tenant_id = pz.tenant_id AND s.product_id = pz.sku_id AND s.status = 2
      ), 0)
      ELSE 0
    END) AS remaining_retail_fen,
    SUM(pz.remaining * CASE
      WHEN pz.prize_kind = 1 THEN pz.cash_fen
      WHEN pz.sku_id > 0 THEN COALESCE(prod2.cost_amount_minor, 0)
      ELSE 0
    END) AS remaining_normal_cost_fen,
    0 AS sp_remaining
  FROM gacha_play.match_prizes pz
  LEFT JOIN gacha_catalog.products prod2
    ON prod2.tenant_id = pz.tenant_id AND prod2.id = pz.sku_id
  WHERE pz.tenant_id = ?
  GROUP BY pz.pool_id
) rem ON rem.pool_id = p.id
WHERE p.tenant_id = ? AND p.status <> 3
ORDER BY p.id DESC`
