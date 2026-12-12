package infinite

import (
	"context"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"

	"lucky/apps/gacha/internal/drawengine"
	"lucky/pkg/utils/kafka"
	"lucky/pkg/utils/poolconfig"
	"lucky/pkg/utils/tenantctx"

	infinitepb "lucky/apps/gacha/infinite"

	"github.com/go-sql-driver/mysql"
	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

var (
	errNotFound        = errors.New("not found")
	errConflict        = errors.New("conflict")
	errInvalid         = errors.New("invalid")
	errPrizeExhausted  = errors.New("prize exhausted")
	errUnauthenticated = errors.New("unauthenticated")
)

// isMySQLDeadlock 判断事务失败是否由 InnoDB 1213 死锁引起。
func isMySQLDeadlock(err error) bool {
	var mysqlErr *mysql.MySQLError
	if errors.As(err, &mysqlErr) {
		return mysqlErr.Number == 1213
	}
	return strings.Contains(err.Error(), "Deadlock found")
}

type Server struct {
	infinitepb.UnimplementedInfiniteServer
	db *gorm.DB
}

// infiniteQuantityWeighted 解析奖池概率策略。
// server_v2 的 KUJI 默认按剩余数量，只有显式配置 FIXED_WEIGHT 才按 weight。
func infiniteQuantityWeighted(configJSON string) bool {
	var cfg struct {
		ProbabilityStrategy string `json:"probabilityStrategy"`
	}
	if err := json.Unmarshal([]byte(configJSON), &cfg); err == nil {
		if strings.EqualFold(strings.TrimSpace(cfg.ProbabilityStrategy), "FIXED_WEIGHT") {
			return false
		}
	}
	return true
}

// NewServer 创建无限赏 RPC 服务。db 由 svc 层注入，所有数据库读写都必须带 tenant_id。
func NewServer(db *gorm.DB) *Server {
	return &Server{db: db}
}

type poolRow struct {
	ID          int64      `gorm:"column:id"`
	Name        string     `gorm:"column:name"`
	Status      int32      `gorm:"column:status"`
	PriceFen    int64      `gorm:"column:price_fen"`
	ConfigJSON  string     `gorm:"column:config_json"`
	Version     int32      `gorm:"column:version"`
	PublishedAt *time.Time `gorm:"column:published_at"`
	CreatedAt   time.Time  `gorm:"column:created_at"`
	UpdatedAt   time.Time  `gorm:"column:updated_at"`
}

type prizeRow struct {
	ID               int64  `gorm:"column:id"`
	PoolID           int64  `gorm:"column:pool_id"`
	PrizeIndex       int32  `gorm:"column:prize_index"`
	Name             string `gorm:"column:name"`
	Grade            string `gorm:"column:grade"`
	Weight           int32  `gorm:"column:weight"`
	StockMode        int32  `gorm:"column:stock_mode"`
	Quantity         int32  `gorm:"column:quantity"`
	Remaining        int32  `gorm:"column:remaining"`
	PrizeKind        int32  `gorm:"column:prize_kind"`
	CashFen          int64  `gorm:"column:cash_fen"`
	PointsAmount     int64  `gorm:"column:points_amount"`
	CouponTemplateNo string `gorm:"column:coupon_template_no"`
	ImageURL         string `gorm:"column:image_url"`
	SkuID            int64  `gorm:"column:sku_id"`
	BoxTemplateID    int64  `gorm:"column:box_template_id"`
	GroupCode        string `gorm:"column:group_code"`
}

type groupRow struct {
	ID        int64  `gorm:"column:id"`
	GroupCode string `gorm:"column:group_code"`
	Name      string `gorm:"column:name"`
	Weight    int32  `gorm:"column:weight"`
	SortOrder int32  `gorm:"column:sort_order"`
}

type orderRow struct {
	ID            int64      `gorm:"column:id"`
	RequestID     string     `gorm:"column:request_id"`
	PoolID        int64      `gorm:"column:pool_id"`
	UserID        int64      `gorm:"column:user_id"`
	Count         int32      `gorm:"column:count"`
	AmountFen     int64      `gorm:"column:amount_fen"`
	PaymentMethod int32      `gorm:"column:payment_method"`
	Status        int32      `gorm:"column:status"`
	PaymentID     string     `gorm:"column:payment_id"`
	EngineSeed    string     `gorm:"column:engine_seed"`
	CreatedAt     time.Time  `gorm:"column:created_at"`
	Awards        []awardRow `gorm:"-"`
}

type awardRow struct {
	ID               int64  `gorm:"column:id"`
	RequestID        string `gorm:"column:request_id"`
	PoolID           int64  `gorm:"column:pool_id"`
	UserID           int64  `gorm:"column:user_id"`
	PrizeIndex       int32  `gorm:"column:prize_index"`
	Unit             int32  `gorm:"column:unit"`
	Name             string `gorm:"column:name"`
	Grade            string `gorm:"column:grade"`
	PrizeKind        int32  `gorm:"column:prize_kind"`
	CashFen          int64  `gorm:"column:cash_fen"`
	PointsAmount     int64  `gorm:"column:points_amount"`
	CouponTemplateNo string `gorm:"column:coupon_template_no"`
	ImageURL         string `gorm:"column:image_url"`
	SkuID            int64  `gorm:"column:sku_id"`
	BoxTemplateID    int64  `gorm:"column:box_template_id"`
}

// tenantID 从 RPC metadata/context 读取租户 ID。
// 缺失、解析失败或非正数都按未认证处理，避免跨租户读写。
func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, errUnauthenticated
	}
	return id, nil
}

// GetPool 返回赏池详情，包括奖品、分组、资格绑定和展示概率。
// 前台和后台共用；是否可购买由调用方根据 status 判断。
func (s *Server) GetPool(ctx context.Context, in *infinitepb.GetPoolRequest) (*infinitepb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var p poolRow
	res := s.db.WithContext(ctx).Raw(`SELECT id, name, status, price_fen, config_json, version, published_at, created_at, updated_at
		FROM infinite_pools WHERE tenant_id = ? AND id = ?`, tenant, in.PoolId).Scan(&p)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	prizes, err := s.loadPrizes(ctx, tenant, in.PoolId)
	if err != nil {
		return nil, err
	}
	groups, err := s.loadGroups(ctx, tenant, in.PoolId)
	if err != nil {
		return nil, err
	}
	return &infinitepb.PoolResponse{Pool: toPool(p, prizes, groups)}, nil
}

// GetPoolStats 返回赏池累计抽数和各奖品分组“距上次命中”的抽数。
// 累计抽数优先读 game_sessions.state，旧订单状态仅作为兼容回退。
func (s *Server) GetPoolStats(ctx context.Context, in *infinitepb.PoolStatsRequest) (*infinitepb.PoolStatsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if in.PoolId <= 0 {
		return nil, errInvalid
	}
	var exists int64
	if err := s.db.WithContext(ctx).Raw(`SELECT COUNT(*) FROM infinite_pools WHERE tenant_id=? AND id=?`, tenant, in.PoolId).Scan(&exists).Error; err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, errNotFound
	}
	var total int64
	if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(o.count),0) FROM infinite_orders o
		LEFT JOIN game_sessions gs ON gs.tenant_id=o.tenant_id AND gs.mode='infinite' AND gs.request_id=o.request_id
		WHERE o.tenant_id=? AND o.pool_id=? AND COALESCE(gs.state,o.status) IN (?,?)`,
		tenant, in.PoolId, orderDrawn, orderGranted).Scan(&total).Error; err != nil {
		return nil, err
	}
	stats := &infinitepb.PoolStats{PoolId: in.PoolId, TotalDraws: total}
	groups, err := s.loadGroups(ctx, tenant, in.PoolId)
	if err != nil {
		return nil, err
	}
	for _, g := range groups {
		var last struct {
			ID        int64     `gorm:"column:id"`
			CreatedAt time.Time `gorm:"column:created_at"`
		}
		res := s.db.WithContext(ctx).Raw(`SELECT o.id, o.created_at
			FROM infinite_orders o
			JOIN infinite_awards a ON a.tenant_id=o.tenant_id AND a.request_id=o.request_id
			JOIN infinite_prizes p ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
			LEFT JOIN game_sessions gs ON gs.tenant_id=o.tenant_id AND gs.mode='infinite' AND gs.request_id=o.request_id
			WHERE o.tenant_id=? AND o.pool_id=? AND COALESCE(gs.state,o.status) IN (?,?) AND p.group_code=?
			ORDER BY o.id DESC LIMIT 1`, tenant, in.PoolId, orderDrawn, orderGranted, g.GroupCode).Scan(&last)
		if res.Error != nil {
			return nil, res.Error
		}
		item := &infinitepb.GroupStats{GroupCode: g.GroupCode, Name: g.Name}
		if res.RowsAffected == 0 {
			item.DrawsSinceLastHit = total
		} else {
			var since int64
			if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(o.count),0) FROM infinite_orders o
				LEFT JOIN game_sessions gs ON gs.tenant_id=o.tenant_id AND gs.mode='infinite' AND gs.request_id=o.request_id
				WHERE o.tenant_id=? AND o.pool_id=? AND COALESCE(gs.state,o.status) IN (?,?) AND o.id > ?`,
				tenant, in.PoolId, orderDrawn, orderGranted, last.ID).Scan(&since).Error; err != nil {
				return nil, err
			}
			item.DrawsSinceLastHit = since
			item.LastHitAt = last.CreatedAt.Unix()
		}
		stats.Groups = append(stats.Groups, item)
	}
	return &infinitepb.PoolStatsResponse{Stats: stats}, nil
}

// ListPools 返回前台在售赏池，仅包含 LIVE 状态，按 id 倒序分页。
func (s *Server) ListPools(ctx context.Context, in *infinitepb.ListPoolsRequest) (*infinitepb.ListPoolsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	limit := int(in.PageSize)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := parseOffset(in.PageToken)
	var rows []poolRow
	if err := s.db.WithContext(ctx).Raw(`SELECT id, name, status, price_fen, config_json, version, published_at, created_at, updated_at
		FROM infinite_pools WHERE tenant_id = ? AND status = ? ORDER BY id DESC LIMIT ? OFFSET ?`,
		tenant, poolLive, limit, offset).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &infinitepb.ListPoolsResponse{}
	for _, p := range rows {
		prizes, err := s.loadPrizes(ctx, tenant, p.ID)
		if err != nil {
			return nil, err
		}
		groups, err := s.loadGroups(ctx, tenant, p.ID)
		if err != nil {
			return nil, err
		}
		out.Pools = append(out.Pools, toPool(p, prizes, groups))
	}
	if len(rows) == limit {
		out.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return out, nil
}

// Draw 是无限赏的核心抽奖入口。
//
// 关键约束：
//   - request_id 全局幂等：重复请求校验参数后直接读回已有订单；
//   - 单次最多 200 抽；
//   - engine_seed 必须是 32 字节十六进制，保证抽奖结果可审计；
//   - 库存扣减、订单、奖品、记录、状态机和 outbox 在同一个事务内完成；
//   - 遇到 MySQL 1213 死锁时有限重试，事务回滚后重试不会重复扣款或出奖。
func (s *Server) Draw(ctx context.Context, in *infinitepb.DrawRequest) (*infinitepb.OrderResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	in.RequestId = strings.TrimSpace(in.RequestId)
	if in.RequestId == "" || in.UserId <= 0 || in.PoolId <= 0 || in.Count < 1 || in.Count > 200 {
		return nil, errInvalid
	}
	if in.EngineSeed == "" {
		return nil, errInvalid
	}
	if _, err := infiniteSeed(in.EngineSeed); err != nil {
		return nil, err
	}
	// 幂等：同一 request_id 已出过奖时，只校验参数一致后读回，不重复扣库存。
	if existing, err := s.loadOrder(ctx, s.db, tenant, in.RequestId); err == nil {
		if existing.UserID != in.UserId || existing.PoolID != in.PoolId || existing.Count != in.Count ||
			existing.PaymentMethod != int32(in.PaymentMethod) {
			return nil, errConflict
		}
		if existing.EngineSeed != "" && in.EngineSeed != "" && existing.EngineSeed != in.EngineSeed {
			return nil, errConflict
		}
		return &infinitepb.OrderResponse{Order: toOrder(existing)}, nil
	} else if !errors.Is(err, errNotFound) {
		return nil, err
	}

	var out *orderRow
	// 并发抽奖会对多个奖品行做 remaining-1。不同请求的命中顺序不同，
	// 直接按随机结果更新会形成环路并触发 MySQL 1213 死锁。
	// drawPrizes 已按奖品 ID 排序更新；这里再对死锁做有限重试，保证接口稳定。
	const maxDrawAttempts = 3
	for attempt := 0; attempt < maxDrawAttempts; attempt++ {
		out = nil
		err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			var p poolRow
			res := tx.Raw(`SELECT id, name, status, price_fen, config_json, version, published_at, created_at, updated_at
			FROM infinite_pools WHERE tenant_id = ? AND id = ?`, tenant, in.PoolId).Scan(&p)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return errNotFound
			}
			if p.Status != poolLive {
				return errConflict
			}
			prizes, err := s.loadPrizesTx(ctx, tx, tenant, in.PoolId)
			if err != nil {
				return err
			}
			// KUJI 默认按剩余数量；config_json.probabilityStrategy=FIXED_WEIGHT 时按权重。
			awards, err := drawPrizes(ctx, tx, tenant, p.ID, uint64(p.Version), prizes, int(in.Count), in.RequestId, in.UserId, in.EngineSeed, infiniteQuantityWeighted(p.ConfigJSON))
			if err != nil {
				return err
			}
			// 金额由赏池单价 * 抽数计算；钱包冻结/扣款已在 trade 层完成，这里只落订单和奖品。
			amount := p.PriceFen * int64(in.Count)
			if err := tx.Exec(`INSERT INTO infinite_orders
			(tenant_id, request_id, request_hash, pool_id, user_id, count, amount_fen,
			 payment_method, status, payment_id, engine_seed, created_at, updated_at)
			VALUES (?, ?, '', ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
				tenant, in.RequestId, in.PoolId, in.UserId, in.Count, amount, int32(in.PaymentMethod), orderReserved, in.PaymentId, in.EngineSeed).Error; err != nil {
				return err
			}
			var orderID int64
			if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&orderID).Error; err != nil {
				return err
			}
			if err := syncInfiniteSession(ctx, tx, tenant, orderID, in.UserId, in.PoolId,
				in.RequestId, in.Count, amount, orderReserved); err != nil {
				return err
			}
			entries, _ := json.Marshal(awards)
			if err := tx.Exec(`INSERT INTO infinite_records
			(tenant_id, request_id, pool_id, user_id, count, entries_json, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW())`,
				tenant, in.RequestId, in.PoolId, in.UserId, in.Count, string(entries), recordStatusDrawn).Error; err != nil {
				return err
			}
			// 宝箱奖在抽奖事务内直接入吉仓；其他奖品写 PENDING，由 outbox worker 异步发放。
			for _, a := range awards {
				grantStatus := awardPending
				var grantedAt any
				if a.BoxTemplateID > 0 {
					grantStatus = awardGranted
					grantedAt = time.Now()
				}
				if err := tx.Exec(`INSERT INTO infinite_awards
				(tenant_id, request_id, pool_id, user_id, prize_index, unit, prize_kind,
				 cash_fen, points_amount, coupon_template_no, sku_id, box_template_id,
				 grant_status, granted_at, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`,
					tenant, in.RequestId, in.PoolId, in.UserId, a.PrizeIndex, a.Unit, a.PrizeKind,
					a.CashFen, a.PointsAmount, a.CouponTemplateNo, a.SkuID, a.BoxTemplateID,
					grantStatus, grantedAt).Error; err != nil {
					return err
				}
				if a.BoxTemplateID > 0 {
					if err := addInfiniteBoxToWarehouse(ctx, tx, tenant, in.RequestId, in.PoolId, in.UserId, a); err != nil {
						return err
					}
					continue
				}
				if err := saveOutbox(ctx, tx, tenant, fmt.Sprintf("infinite.prize.grant:%s:%d", in.RequestId, a.Unit),
					in.RequestId, "infinite.prize.grant", a); err != nil {
					return err
				}
			}
			// 订单状态和 game_sessions 在同一事务内推进，避免“已出奖但状态未同步”。
			res = tx.Exec(`UPDATE infinite_orders SET status=?, updated_at=NOW()
			WHERE tenant_id=? AND id=? AND status=?`,
				orderDrawn, tenant, orderID, orderReserved)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected != 1 {
				return errConflict
			}
			if err := transitionInfiniteSession(ctx, tx, tenant, orderID, in.UserId, in.PoolId,
				in.RequestId, in.Count, amount, orderReserved, orderDrawn); err != nil {
				return err
			}
			order := orderRow{
				ID: orderID, RequestID: in.RequestId, PoolID: in.PoolId, UserID: in.UserId,
				Count: in.Count, AmountFen: amount, PaymentMethod: int32(in.PaymentMethod),
				Status: orderDrawn, PaymentID: in.PaymentId, CreatedAt: time.Now(), Awards: awards,
			}
			// 完成事件供报表/通知等下游使用；发奖事件按奖品单位逐条写，失败可单独重试。
			if err := saveOutbox(ctx, tx, tenant, "infinite.draw.completed:"+in.RequestId,
				in.RequestId, "infinite.draw.completed", order); err != nil {
				return err
			}
			out = &order
			return nil
		})
		if err == nil {
			break
		}
		if !isMySQLDeadlock(err) || attempt == maxDrawAttempts-1 {
			break
		}
		logx.Errorf("infinite draw deadlock request=%s attempt=%d, retrying: %v", in.RequestId, attempt+1, err)
		select {
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-time.After(time.Duration(attempt+1) * 20 * time.Millisecond):
		}
	}
	if err != nil {
		if existing, e := s.loadOrder(ctx, s.db, tenant, in.RequestId); e == nil {
			return &infinitepb.OrderResponse{Order: toOrder(existing)}, nil
		}
		return nil, err
	}
	kafka.NotifyOutbox(kafka.OutboxNotifyGacha)
	return &infinitepb.OrderResponse{Order: toOrder(out)}, nil
}

// addInfiniteBoxToWarehouse 把无限赏命中的宝箱直接写入吉仓。
// 宝箱不经过 outbox：抽奖事务内入仓，source_key 保证同一奖品单位只入仓一次。
func addInfiniteBoxToWarehouse(ctx context.Context, tx *gorm.DB, tenant int64, requestID string, poolID, userID int64, a awardRow) error {
	var tpl struct {
		ExpiresDays int32  `gorm:"column:expires_days"`
		ImageURL    string `gorm:"column:image_url"`
	}
	res := tx.WithContext(ctx).Raw(`SELECT expires_days, image_url FROM box_templates
		WHERE tenant_id = ? AND id = ? AND status = ?`, tenant, a.BoxTemplateID, boxEnabled).Scan(&tpl)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return fmt.Errorf("%w: box template not found", errNotFound)
	}
	var expiresAt *time.Time
	if tpl.ExpiresDays > 0 {
		t := time.Now().AddDate(0, 0, int(tpl.ExpiresDays))
		expiresAt = &t
	}
	sourceKey := fmt.Sprintf("infinite:%s:%d:%d", requestID, a.PrizeIndex, a.Unit)
	return tx.WithContext(ctx).Exec(`INSERT INTO user_warehouse_items
		(tenant_id, user_id, item_type, source_type, source_request_id, source_key, pool_id, prize_index,
		 box_template_id, sku_id, name, image_url, quantity, status, expires_at, created_at, updated_at)
		VALUES (?, ?, ?, 'infinite', ?, ?, ?, ?, ?, 0, ?, ?, 1, ?, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE id=id`,
		tenant, userID, warehouseItemBox, requestID, sourceKey, poolID, a.PrizeIndex, a.BoxTemplateID,
		a.Name, tpl.ImageURL, warehouseStatusInWarehouse, expiresAt).Error
}

// GetOrder 按 request_id 查询订单及奖品明细。
// 传入 user_id 时会校验归属，防止越权读取他人订单。
func (s *Server) GetOrder(ctx context.Context, in *infinitepb.GetOrderRequest) (*infinitepb.OrderResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	order, err := s.loadOrder(ctx, s.db, tenant, in.RequestId)
	if err != nil {
		return nil, err
	}
	if in.UserId > 0 && order.UserID != in.UserId {
		return nil, errConflict
	}
	return &infinitepb.OrderResponse{Order: toOrder(order)}, nil
}

// ListRecords 返回用户/赏池维度的抽奖记录，只包含已出奖状态。
// 每条记录会附带奖品明细，按创建时间倒序分页。
func (s *Server) ListRecords(ctx context.Context, in *infinitepb.ListRecordsRequest) (*infinitepb.ListRecordsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	limit := int(in.PageSize)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := parseOffset(in.PageToken)
	q := `SELECT o.id, o.request_id, o.pool_id, o.user_id, o.count, o.amount_fen,
		o.payment_method, COALESCE(gs.state, o.status) AS status, o.payment_id, o.created_at
		FROM infinite_orders o
		LEFT JOIN game_sessions gs ON gs.tenant_id=o.tenant_id AND gs.mode='infinite' AND gs.request_id=o.request_id
		WHERE o.tenant_id = ? AND COALESCE(gs.state, o.status) = ?`
	args := []any{tenant, orderDrawn}
	if in.UserId > 0 {
		q += " AND o.user_id = ?"
		args = append(args, in.UserId)
	}
	if in.PoolId > 0 {
		q += " AND o.pool_id = ?"
		args = append(args, in.PoolId)
	}
	q += " ORDER BY o.created_at DESC, o.id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	var rows []orderRow
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &infinitepb.ListRecordsResponse{}
	for _, o := range rows {
		awards, err := s.loadAwards(ctx, tenant, o.RequestID, o.UserID)
		if err != nil {
			return nil, err
		}
		o.Awards = awards
		out.Records = append(out.Records, toOrder(&o))
	}
	if len(rows) == limit {
		out.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return out, nil
}

// CreatePool 创建 DRAFT 状态的无限赏池，并写入奖品和分组。
// 当前发放引擎只支持 FINITE 库存；UNLIMITED 预留给后续模式。
// 创建后还需要 PublishPool 才会对前台可见。
func (s *Server) CreatePool(ctx context.Context, in *infinitepb.CreatePoolRequest) (*infinitepb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" || in.PriceFen <= 0 || len(in.Prizes) == 0 {
		return nil, errInvalid
	}
	configJSON := defaultJSON(in.ConfigJson)
	if _, _, err := poolconfig.ParseEligibilityBindings(configJSON); err != nil {
		return nil, fmt.Errorf("%w: %v", errInvalid, err)
	}
	var poolID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO infinite_pools
			(tenant_id, name, status, price_fen, config_json, version, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 1, NOW(), NOW())`,
			tenant, in.Name, poolDraft, in.PriceFen, configJSON).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&poolID).Error; err != nil {
			return err
		}
		if err := insertGroupsTx(ctx, tx, tenant, poolID, in.Groups); err != nil {
			return err
		}
		for _, p := range in.Prizes {
			if p.PrizeIndex <= 0 || strings.TrimSpace(p.Name) == "" || p.Weight <= 0 {
				return errInvalid
			}
			// 当前发放引擎只支持 FINITE；UNLIMITED 预留给后续模式。
			stockMode := int32(p.StockMode)
			quantity := p.Quantity
			remaining := p.Remaining
			if stockMode != stockFinite || quantity <= 0 || remaining < 0 || remaining > quantity {
				return errInvalid
			}
			if p.PrizeKind == 0 {
				return errInvalid
			}
			if p.PrizeKind == 5 && p.BoxTemplateId <= 0 {
				return errInvalid
			}
			if err := tx.Exec(`INSERT INTO infinite_prizes
				(tenant_id, pool_id, prize_index, name, grade, weight, stock_mode, quantity, remaining,
				 prize_kind, cash_fen, points_amount, coupon_template_no, image_url, sku_id, box_template_id, group_code, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
				tenant, poolID, p.PrizeIndex, p.Name, p.Grade, p.Weight, stockMode, quantity, remaining,
				int32(p.PrizeKind), p.CashFen, p.PointsAmount, p.CouponTemplateNo, p.ImageUrl, p.SkuId, p.BoxTemplateId, p.GroupCode).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: poolID})
}

// UpdatePool 更新 DRAFT 赏池。
// 用 FOR UPDATE 锁住赏池行，避免并发编辑；替换奖品/分组时先删后插，并递增 version。
func (s *Server) UpdatePool(ctx context.Context, in *infinitepb.UpdatePoolRequest) (*infinitepb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.ConfigJson) != "" {
		if _, _, err := poolconfig.ParseEligibilityBindings(in.ConfigJson); err != nil {
			return nil, fmt.Errorf("%w: %v", errInvalid, err)
		}
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var p poolRow
		res := tx.Raw(`SELECT id, name, status, price_fen, config_json, version, published_at, created_at, updated_at
			FROM infinite_pools WHERE tenant_id = ? AND id = ? FOR UPDATE`, tenant, in.PoolId).Scan(&p)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return errNotFound
		}
		if p.Status != poolDraft {
			return errConflict
		}
		name := p.Name
		if in.Name != "" {
			name = in.Name
		}
		price := p.PriceFen
		if in.PriceFen > 0 {
			price = in.PriceFen
		}
		config := p.ConfigJSON
		if in.ConfigJson != "" {
			config = in.ConfigJson
		}
		if err := tx.Exec(`UPDATE infinite_pools SET name=?, price_fen=?, config_json=?, version=version+1, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, name, price, config, tenant, in.PoolId).Error; err != nil {
			return err
		}
		if len(in.Prizes) > 0 || len(in.Groups) > 0 {
			if len(in.Prizes) > 0 {
				if err := tx.Exec("DELETE FROM infinite_prizes WHERE tenant_id=? AND pool_id=?", tenant, in.PoolId).Error; err != nil {
					return err
				}
			}
			if len(in.Groups) > 0 {
				if err := tx.Exec("DELETE FROM infinite_prize_groups WHERE tenant_id=? AND pool_id=?", tenant, in.PoolId).Error; err != nil {
					return err
				}
				if err := insertGroupsTx(ctx, tx, tenant, in.PoolId, in.Groups); err != nil {
					return err
				}
			}
			for _, prize := range in.Prizes {
				if prize.PrizeIndex <= 0 || strings.TrimSpace(prize.Name) == "" || prize.Weight <= 0 {
					return errInvalid
				}
				stockMode := int32(prize.StockMode)
				quantity, remaining := prize.Quantity, prize.Remaining
				if stockMode != stockFinite || quantity <= 0 || remaining < 0 || remaining > quantity {
					return errInvalid
				}
				if prize.PrizeKind == 0 {
					return errInvalid
				}
				if prize.PrizeKind == 5 && prize.BoxTemplateId <= 0 {
					return errInvalid
				}
				if err := tx.Exec(`INSERT INTO infinite_prizes
					(tenant_id, pool_id, prize_index, name, grade, weight, stock_mode, quantity, remaining,
					 prize_kind, cash_fen, points_amount, coupon_template_no, image_url, sku_id, box_template_id, group_code, created_at, updated_at)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
					tenant, in.PoolId, prize.PrizeIndex, prize.Name, prize.Grade, prize.Weight, stockMode,
					quantity, remaining, int32(prize.PrizeKind), prize.CashFen, prize.PointsAmount,
					prize.CouponTemplateNo, prize.ImageUrl, prize.SkuId, prize.BoxTemplateId, prize.GroupCode).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: in.PoolId})
}

// PublishPool 将 DRAFT 或 OFFLINE 赏池上架为 LIVE。
// 已下架赏池允许重新上架，保留原奖品和库存。
func (s *Server) PublishPool(ctx context.Context, in *infinitepb.PoolKeyRequest) (*infinitepb.PoolResponse, error) {
	resp, err := s.setStatus(ctx, in.PoolId, 0, 1)
	if err == nil {
		return resp, nil
	}
	// 已下架的赏池允许重新上架。
	return s.setStatus(ctx, in.PoolId, 2, 1)
}

// OfflinePool 将 LIVE 赏池下架为 OFFLINE，不影响已产生的订单和奖品。
func (s *Server) OfflinePool(ctx context.Context, in *infinitepb.PoolKeyRequest) (*infinitepb.PoolResponse, error) {
	return s.setStatus(ctx, in.PoolId, 1, 2)
}

// setStatus 用状态条件更新实现 CAS：只有当前状态等于 from 时才迁移到 to。
// 迁移到 LIVE 时刷新 published_at；其他状态保留首次发布时间。
func (s *Server) setStatus(ctx context.Context, poolID int64, from, to int32) (*infinitepb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	res := s.db.WithContext(ctx).Exec(`UPDATE infinite_pools
		SET status=?, version=version+1, published_at=IF(?=?, NOW(), published_at), updated_at=NOW()
		WHERE tenant_id=? AND id=? AND status=?`, to, to, poolLive, tenant, poolID, from)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errConflict
	}
	return s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: poolID})
}

// ListAdminPools 返回后台赏池列表，可按 proto 状态筛选。
// 与前台 ListPools 不同，这里包含 DRAFT/OFFLINE 等所有状态。
func (s *Server) ListAdminPools(ctx context.Context, in *infinitepb.ListAdminPoolsRequest) (*infinitepb.ListAdminPoolsResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	limit := int(in.PageSize)
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	offset := parseOffset(in.PageToken)
	q := `SELECT id, name, status, price_fen, config_json, version, published_at, created_at, updated_at
		FROM infinite_pools WHERE tenant_id = ?`
	args := []any{tenant}
	if in.Status != infinitepb.PoolStatus_POOL_STATUS_UNSPECIFIED {
		q += " AND status = ?"
		args = append(args, fromProtoPoolStatus(in.Status))
	}
	q += " ORDER BY id DESC LIMIT ? OFFSET ?"
	args = append(args, limit, offset)
	var rows []poolRow
	if err := s.db.WithContext(ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &infinitepb.ListAdminPoolsResponse{}
	for _, p := range rows {
		prizes, err := s.loadPrizes(ctx, tenant, p.ID)
		if err != nil {
			return nil, err
		}
		groups, err := s.loadGroups(ctx, tenant, p.ID)
		if err != nil {
			return nil, err
		}
		out.Pools = append(out.Pools, toPool(p, prizes, groups))
	}
	if len(rows) == limit {
		out.NextPageToken = fmt.Sprintf("%d", offset+limit)
	}
	return out, nil
}

// loadPrizes 在非事务场景加载赏池全部奖品，按 prize_index 升序。
func (s *Server) loadPrizes(ctx context.Context, tenant, poolID int64) ([]prizeRow, error) {
	return s.loadPrizesTx(ctx, s.db, tenant, poolID)
}

// loadPrizesTx 在指定事务内加载奖品。
// 抽奖事务使用它读取最新 remaining，避免事务外读到过期库存。
func (s *Server) loadPrizesTx(ctx context.Context, tx *gorm.DB, tenant, poolID int64) ([]prizeRow, error) {
	var rows []prizeRow
	err := tx.WithContext(ctx).Raw(`SELECT id, pool_id, prize_index, name, grade, weight, stock_mode,
		quantity, remaining, prize_kind, cash_fen, points_amount, coupon_template_no, image_url, sku_id, box_template_id, group_code
		FROM infinite_prizes WHERE tenant_id = ? AND pool_id = ? ORDER BY prize_index`, tenant, poolID).Scan(&rows).Error
	return rows, err
}

// loadGroups 在非事务场景加载奖品分组，按 sort_order、id 升序。
func (s *Server) loadGroups(ctx context.Context, tenant, poolID int64) ([]groupRow, error) {
	return s.loadGroupsTx(ctx, s.db, tenant, poolID)
}

// loadGroupsTx 在指定事务内加载奖品分组。
func (s *Server) loadGroupsTx(ctx context.Context, tx *gorm.DB, tenant, poolID int64) ([]groupRow, error) {
	var rows []groupRow
	err := tx.WithContext(ctx).Raw(`SELECT id, group_code, name, weight, sort_order
		FROM infinite_prize_groups WHERE tenant_id = ? AND pool_id = ? ORDER BY sort_order, id`,
		tenant, poolID).Scan(&rows).Error
	return rows, err
}

// insertGroupsTx 在事务内批量插入奖品分组。
// group_code/name 不能为空，weight 不能为负，同一赏池内 group_code 不能重复。
func insertGroupsTx(ctx context.Context, tx *gorm.DB, tenant, poolID int64, groups []*infinitepb.PrizeGroup) error {
	seen := make(map[string]struct{}, len(groups))
	for _, g := range groups {
		if g == nil {
			continue
		}
		code := strings.TrimSpace(g.GroupCode)
		if code == "" || strings.TrimSpace(g.Name) == "" || g.Weight < 0 {
			return errInvalid
		}
		if _, ok := seen[code]; ok {
			return errInvalid
		}
		seen[code] = struct{}{}
		if err := tx.WithContext(ctx).Exec(`INSERT INTO infinite_prize_groups
			(tenant_id, pool_id, group_code, name, weight, sort_order, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, NOW(), NOW())`,
			tenant, poolID, code, g.Name, g.Weight, g.SortOrder).Error; err != nil {
			return err
		}
	}
	return nil
}

// loadOrder 读取订单并合并奖品明细。
// 状态优先取 game_sessions.state；infinite_orders.status 只作为历史兼容回退。
func (s *Server) loadOrder(ctx context.Context, tx *gorm.DB, tenant int64, requestID string) (*orderRow, error) {
	var o orderRow
	res := tx.WithContext(ctx).Raw(`SELECT o.id, o.request_id, o.pool_id, o.user_id, o.count, o.amount_fen,
		o.payment_method, COALESCE(gs.state, o.status) AS status, o.payment_id, o.engine_seed, o.created_at
		FROM infinite_orders o
		LEFT JOIN game_sessions gs ON gs.tenant_id=o.tenant_id AND gs.mode='infinite' AND gs.request_id=o.request_id
		WHERE o.tenant_id = ? AND o.request_id = ?`, tenant, requestID).Scan(&o)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	o.Awards, _ = s.loadAwards(ctx, tenant, requestID, o.UserID)
	return &o, nil
}

// loadAwards 按 request_id + user_id 读取奖品明细，并关联奖品表补全名称/档位/图片。
// 返回顺序按 unit 升序，保证前端展示与抽奖单位一致。
func (s *Server) loadAwards(ctx context.Context, tenant int64, requestID string, userID int64) ([]awardRow, error) {
	var rows []awardRow
	err := s.db.WithContext(ctx).Raw(`SELECT a.id, a.request_id, a.pool_id, a.user_id, a.prize_index, a.unit,
		p.name, p.grade, a.prize_kind, a.cash_fen, a.points_amount, a.coupon_template_no, p.image_url, a.sku_id, a.box_template_id
		FROM infinite_awards a
		LEFT JOIN infinite_prizes p ON p.tenant_id=a.tenant_id AND p.pool_id=a.pool_id AND p.prize_index=a.prize_index
		WHERE a.tenant_id=? AND a.request_id=? AND a.user_id=? ORDER BY a.unit`,
		tenant, requestID, userID).Scan(&rows).Error
	return rows, err
}

// infiniteSeed 校验并解码 64 位十六进制种子为 32 字节。
// 种子参与 drawengine 的确定性计算，是抽奖审计和幂等复现的基础。
func infiniteSeed(seedHex string) ([]byte, error) {
	if len(seedHex) != 64 {
		return nil, errInvalid
	}
	raw, err := hex.DecodeString(seedHex)
	if err != nil || len(raw) != 32 {
		return nil, errInvalid
	}
	return raw, nil
}

// drawPrizes 执行一次无限赏抽奖并扣减库存。
//
// 流程：
//  1. 过滤可抽奖品：FINITE 看 remaining，UNLIMITED 使用固定剩余量；
//  2. 调用 drawengine 按 request_id + seed 生成确定性结果；
//  3. 将命中结果映射回奖品行；
//  4. 按奖品行 ID 升序扣库存，避免并发事务交叉加锁；
//  5. 库存被并发抢空时用 pickPrize 选 fallback 奖；
//  6. 最终按 unit 排序返回，保持奖品单位与请求顺序一致。
func drawPrizes(ctx context.Context, tx *gorm.DB, tenant int64, poolID int64, poolVersion uint64, prizes []prizeRow, count int, requestID string, userID int64, engineSeed string, quantityWeighted bool) ([]awardRow, error) {
	seed, err := infiniteSeed(engineSeed)
	if err != nil {
		return nil, err
	}
	available := make([]prizeRow, 0, len(prizes))
	entries := make([]drawengine.Entry, 0, len(prizes))
	for i := range prizes {
		p := prizes[i]
		if p.StockMode == stockUnlimited || (p.StockMode == stockFinite && p.Remaining > 0) {
			available = append(available, p)
			if p.Weight <= 0 {
				continue
			}
			remaining := uint32(1)
			if p.StockMode == stockFinite {
				remaining = uint32(p.Remaining)
			} else {
				remaining = unlimitedDrawRemaining
			}
			entries = append(entries, drawengine.Entry{
				EntryID: uint64(p.PrizeIndex), Weight: uint64(p.Weight), Remaining: remaining,
			})
		}
	}
	if len(entries) == 0 {
		return nil, errPrizeExhausted
	}
	result, err := drawengine.Draw(requestID, uint64(poolID), poolVersion, seed, uint32(count), entries, quantityWeighted)
	if err != nil {
		return nil, err
	}
	type pendingUnit struct {
		unit  int
		prize prizeRow
	}
	units := make([]pendingUnit, 0, count)
	for unit, outcome := range result.Outcomes {
		idx := -1
		for i, p := range prizes {
			if uint64(p.PrizeIndex) == outcome.EntryID {
				idx = i
				break
			}
		}
		if idx < 0 {
			return nil, errPrizeExhausted
		}
		units = append(units, pendingUnit{unit: unit, prize: prizes[idx]})
	}
	// 所有并发事务都按奖品行 ID 升序扣库存，避免交叉加锁形成死锁。
	sort.Slice(units, func(i, j int) bool {
		if units[i].prize.ID != units[j].prize.ID {
			return units[i].prize.ID < units[j].prize.ID
		}
		return units[i].unit < units[j].unit
	})
	awards := make([]awardRow, 0, count)
	for _, item := range units {
		unit := item.unit
		p := item.prize
		if p.StockMode == stockFinite {
			res := tx.WithContext(ctx).Exec("UPDATE infinite_prizes SET remaining=remaining-1 WHERE tenant_id=? AND id=? AND remaining>0", tenant, p.ID)
			if res.Error != nil {
				return nil, res.Error
			}
			if res.RowsAffected == 0 {
				fallback, ferr := pickPrize(ctx, tx, tenant, poolID, poolVersion, &available, fmt.Sprintf("%s:fallback:%d", requestID, unit), seed, quantityWeighted)
				if ferr != nil {
					return nil, ferr
				}
				p = *fallback
			}
		}
		awards = append(awards, awardRow{
			RequestID: requestID, PoolID: p.PoolID, UserID: userID, PrizeIndex: p.PrizeIndex,
			Unit: int32(unit + 1), Name: p.Name, Grade: p.Grade, PrizeKind: p.PrizeKind,
			CashFen: p.CashFen, PointsAmount: p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo, ImageURL: p.ImageURL, SkuID: p.SkuID, BoxTemplateID: p.BoxTemplateID,
		})
	}
	sort.Slice(awards, func(i, j int) bool { return awards[i].Unit < awards[j].Unit })
	return awards, nil
}

// pickPrize 在目标奖品库存被并发抢空时选一个 fallback 奖品。
// 每次尝试重新构造可用奖品集合；扣库存失败就把该奖品移出集合后重试。
// drawKey 会附加 attempt 后缀，保证每次 fallback 的结果仍然确定可复现。
func pickPrize(ctx context.Context, tx *gorm.DB, tenant int64, poolID int64, poolVersion uint64, prizes *[]prizeRow, drawKey string, seed []byte, quantityWeighted bool) (*prizeRow, error) {
	for attempt := 0; attempt <= len(*prizes)+5; attempt++ {
		if len(*prizes) == 0 {
			return nil, errPrizeExhausted
		}
		entries := make([]drawengine.Entry, 0, len(*prizes))
		indexes := make([]int, 0, len(*prizes))
		for i := range *prizes {
			p := &(*prizes)[i]
			if p.Weight <= 0 || (p.StockMode == stockFinite && p.Remaining <= 0) {
				continue
			}
			remaining := uint32(1)
			if p.StockMode == stockFinite && p.Remaining > 1 {
				remaining = uint32(p.Remaining)
			}
			if p.StockMode == stockUnlimited {
				remaining = unlimitedDrawRemaining
			}
			indexes = append(indexes, i)
			entries = append(entries, drawengine.Entry{
				EntryID: uint64(len(entries) + 1), Weight: uint64(p.Weight), Remaining: remaining,
			})
		}
		if len(entries) == 0 {
			return nil, errPrizeExhausted
		}
		key := drawKey + ":" + strconv.Itoa(attempt)
		outcome, err := drawengine.Draw(key, uint64(poolID), poolVersion, seed, 1, entries, quantityWeighted)
		if err != nil {
			return nil, err
		}
		idx := indexes[outcome.Outcomes[0].EntryID-1]
		p := &(*prizes)[idx]
		if p.StockMode == stockFinite {
			res := tx.WithContext(ctx).Exec("UPDATE infinite_prizes SET remaining=remaining-1 WHERE tenant_id=? AND id=? AND remaining>0", tenant, p.ID)
			if res.Error != nil {
				return nil, res.Error
			}
			if res.RowsAffected == 0 {
				*prizes = append((*prizes)[:idx], (*prizes)[idx+1:]...)
				continue
			}
			p.Remaining--
			if p.Remaining <= 0 {
				*prizes = append((*prizes)[:idx], (*prizes)[idx+1:]...)
			}
		}
		return p, nil
	}
	return nil, errPrizeExhausted
}

// saveOutbox 在抽奖事务内写入 PENDING 发奖事件。
// event_key 由 caller 生成，保证同一请求/奖品单位不会重复入队；payload 统一转 JSON。
func saveOutbox(ctx context.Context, tx *gorm.DB, tenant int64, key, aggregateID, eventType string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Exec(`INSERT INTO infinite_outbox_events
		(tenant_id, event_key, aggregate_id, event_type, payload, status, attempts, next_at, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, 0, NOW(), '', NOW(), NOW())`,
		tenant, key, aggregateID, eventType, string(b), kafka.OutboxStatusPending).Error
}

// toPool 把数据库赏池、奖品、分组转换为 proto。
// 同时解析资格绑定，并根据当前概率策略计算奖品/分组的展示概率。
func toPool(p poolRow, prizes []prizeRow, groups []groupRow) *infinitepb.Pool {
	out := &infinitepb.Pool{
		Id: p.ID, Name: p.Name, Status: toProtoPoolStatus(p.Status),
		PriceFen: p.PriceFen, ConfigJson: p.ConfigJSON, Version: p.Version,
		PublishedAt: unixPtr(p.PublishedAt), CreatedAt: p.CreatedAt.Unix(), UpdatedAt: p.UpdatedAt.Unix(),
	}
	bindings, configured, err := poolconfig.ParseEligibilityBindings(p.ConfigJSON)
	if err != nil {
		logx.Errorf("infinite pool %d eligibility bindings: %v", p.ID, err)
	} else {
		out.EligibilityConfigured = configured
		for _, binding := range bindings {
			out.EligibilityBindings = append(out.EligibilityBindings, &infinitepb.EligibilityBinding{
				Scene: binding.Scene, PolicyId: binding.PolicyID, PolicyVersion: binding.PolicyVersion,
			})
		}
	}
	// 展示概率必须与实际抽取策略一致：KUJI 按 remaining，FIXED_WEIGHT 按 weight。
	quantityWeighted := infiniteQuantityWeighted(p.ConfigJSON)
	selectionWeight := func(prize prizeRow) int64 {
		if quantityWeighted {
			if prize.StockMode == stockFinite {
				if prize.Remaining <= 0 {
					return 0
				}
				return int64(prize.Remaining)
			}
			return int64(unlimitedDrawRemaining)
		}
		return int64(prize.Weight)
	}
	var totalWeight int64
	for _, prize := range prizes {
		if w := selectionWeight(prize); w > 0 {
			totalWeight += w
		}
	}
	// KUJI 单层概率：档位只做展示/运营分组，概率按当前策略计算。
	groupWeight := make(map[string]int64, len(groups))
	for _, prize := range prizes {
		if w := selectionWeight(prize); w > 0 {
			groupWeight[prize.GroupCode] += w
		}
	}
	groupProbability := make(map[string]string, len(groups))
	for _, g := range groups {
		prob := ""
		if totalWeight > 0 {
			prob = fmt.Sprintf("%.2f%%", float64(groupWeight[g.GroupCode])*100/float64(totalWeight))
		}
		groupProbability[g.GroupCode] = prob
		out.Groups = append(out.Groups, &infinitepb.PrizeGroup{
			GroupCode: g.GroupCode, Name: g.Name, Weight: g.Weight,
			Probability: prob, SortOrder: g.SortOrder,
		})
	}
	for _, prize := range prizes {
		prob := ""
		if totalWeight > 0 {
			prob = fmt.Sprintf("%.2f%%", float64(selectionWeight(prize))*100/float64(totalWeight))
		}
		out.Prizes = append(out.Prizes, &infinitepb.Prize{
			PrizeIndex: prize.PrizeIndex, Name: prize.Name, Grade: prize.Grade,
			Weight: prize.Weight, StockMode: infinitepb.StockMode(prize.StockMode),
			Quantity: prize.Quantity, Remaining: prize.Remaining,
			PrizeKind: infinitepb.PrizeKind(prize.PrizeKind), CashFen: prize.CashFen,
			PointsAmount: prize.PointsAmount, CouponTemplateNo: prize.CouponTemplateNo,
			ImageUrl: prize.ImageURL, SkuId: prize.SkuID,
			BoxTemplateId: prize.BoxTemplateID, GroupCode: prize.GroupCode,
			Probability: prob, GroupProbability: groupProbability[prize.GroupCode],
		})
	}
	return out
}

// toOrder 把订单和奖品明细转换为 proto。
func toOrder(o *orderRow) *infinitepb.Order {
	out := &infinitepb.Order{
		RequestId: o.RequestID, PoolId: o.PoolID, UserId: o.UserID, Count: o.Count,
		AmountFen: o.AmountFen, PaymentMethod: infinitepb.PaymentMethod(o.PaymentMethod),
		Status: infiniteOrderStatus(o.Status), PaymentId: o.PaymentID,
		CreatedAt: o.CreatedAt.Unix(),
	}
	for _, a := range o.Awards {
		out.Awards = append(out.Awards, &infinitepb.Award{
			PrizeIndex: a.PrizeIndex, Unit: a.Unit, Name: a.Name, Grade: a.Grade,
			PrizeKind: infinitepb.PrizeKind(a.PrizeKind), CashFen: a.CashFen,
			PointsAmount: a.PointsAmount, CouponTemplateNo: a.CouponTemplateNo, SkuId: a.SkuID,
			BoxTemplateId: a.BoxTemplateID,
		})
	}
	return out
}

// infiniteOrderStatus 把内部订单/会话状态映射为 proto 订单状态。
// PAID 和 DRAWN 在无限赏里都表示已出奖，对外统一返回 DRAWN。
func infiniteOrderStatus(sqlStatus int32) infinitepb.OrderStatus {
	switch sqlStatus {
	case orderPaid, orderDrawn:
		return infinitepb.OrderStatus_ORDER_STATUS_DRAWN
	case orderGranted:
		return infinitepb.OrderStatus_ORDER_STATUS_GRANTED
	case orderClosed:
		return infinitepb.OrderStatus_ORDER_STATUS_CLOSED
	case orderExpired:
		return infinitepb.OrderStatus_ORDER_STATUS_EXPIRED
	case orderRefunded:
		return infinitepb.OrderStatus_ORDER_STATUS_REFUNDED
	case orderFailed:
		return infinitepb.OrderStatus_ORDER_STATUS_FAILED
	default:
		return infinitepb.OrderStatus_ORDER_STATUS_CREATED
	}
}

// unixPtr 把可空时间转换为 Unix 秒；nil 返回 0，方便 proto 展示。
func unixPtr(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.Unix()
}

// parseOffset 解析分页 token 中的 offset。
// 空串、非法格式和负数都按 0 处理。
func parseOffset(token string) int {
	var n int
	_, _ = fmt.Sscanf(token, "%d", &n)
	if n < 0 {
		return 0
	}
	return n
}

// defaultJSON 保证 config_json 至少是合法的空对象，避免下游 JSON 解析报错。
func defaultJSON(s string) string {
	if s == "" {
		return "{}"
	}
	return s
}
