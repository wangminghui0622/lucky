package infinite

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math/rand/v2"
	"strings"
	"time"

	"lucky/pkg/utils/tenantctx"

	infinitepb "lucky/apps/gacha/infinite"

	"gorm.io/gorm"
)

var (
	errNotFound        = errors.New("not found")
	errConflict        = errors.New("conflict")
	errInvalid         = errors.New("invalid")
	errPrizeExhausted  = errors.New("prize exhausted")
	errUnauthenticated = errors.New("unauthenticated")
)

type Server struct {
	infinitepb.UnimplementedInfiniteServer
	db *gorm.DB
}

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
	IsPrize          bool   `gorm:"column:is_prize"`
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

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, errUnauthenticated
	}
	return id, nil
}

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
	if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(count),0) FROM infinite_orders
		WHERE tenant_id=? AND pool_id=? AND status IN (4,5)`, tenant, in.PoolId).Scan(&total).Error; err != nil {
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
			WHERE o.tenant_id=? AND o.pool_id=? AND o.status IN (4,5) AND p.group_code=?
			ORDER BY o.id DESC LIMIT 1`, tenant, in.PoolId, g.GroupCode).Scan(&last)
		if res.Error != nil {
			return nil, res.Error
		}
		item := &infinitepb.GroupStats{GroupCode: g.GroupCode, Name: g.Name}
		if res.RowsAffected == 0 {
			item.DrawsSinceLastHit = total
		} else {
			var since int64
			if err := s.db.WithContext(ctx).Raw(`SELECT COALESCE(SUM(count),0) FROM infinite_orders
				WHERE tenant_id=? AND pool_id=? AND status IN (4,5) AND id > ?`, tenant, in.PoolId, last.ID).Scan(&since).Error; err != nil {
				return nil, err
			}
			item.DrawsSinceLastHit = since
			item.LastHitAt = last.CreatedAt.Unix()
		}
		stats.Groups = append(stats.Groups, item)
	}
	return &infinitepb.PoolStatsResponse{Stats: stats}, nil
}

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
		FROM infinite_pools WHERE tenant_id = ? AND status = 1 ORDER BY id DESC LIMIT ? OFFSET ?`,
		tenant, limit, offset).Scan(&rows).Error; err != nil {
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

func (s *Server) Draw(ctx context.Context, in *infinitepb.DrawRequest) (*infinitepb.OrderResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	in.RequestId = strings.TrimSpace(in.RequestId)
	if in.RequestId == "" || in.UserId <= 0 || in.PoolId <= 0 || in.Count < 1 || in.Count > 100 {
		return nil, errInvalid
	}
	if existing, err := s.loadOrder(ctx, s.db, tenant, in.RequestId); err == nil {
		if existing.UserID != in.UserId || existing.PoolID != in.PoolId || existing.Count != in.Count ||
			existing.PaymentMethod != int32(in.PaymentMethod) {
			return nil, errConflict
		}
		return &infinitepb.OrderResponse{Order: toOrder(existing)}, nil
	} else if !errors.Is(err, errNotFound) {
		return nil, err
	}

	var out *orderRow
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
		if p.Status != 1 {
			return errConflict
		}
		prizes, err := s.loadPrizesTx(ctx, tx, tenant, in.PoolId)
		if err != nil {
			return err
		}
		groups, err := s.loadGroupsTx(ctx, tx, tenant, in.PoolId)
		if err != nil {
			return err
		}
		var awards []awardRow
		if len(groups) > 0 {
			awards, err = drawPrizesGrouped(ctx, tx, tenant, groups, prizes, int(in.Count), in.RequestId, in.UserId)
		} else {
			awards, err = drawPrizes(ctx, tx, tenant, prizes, int(in.Count), in.RequestId, in.UserId)
		}
		if err != nil {
			return err
		}
		amount := p.PriceFen * int64(in.Count)
		if err := tx.Exec(`INSERT INTO infinite_orders
			(tenant_id, request_id, request_hash, pool_id, user_id, count, amount_fen,
			 payment_method, status, payment_id, created_at, updated_at)
			VALUES (?, ?, '', ?, ?, ?, ?, ?, 4, ?, NOW(), NOW())`,
			tenant, in.RequestId, in.PoolId, in.UserId, in.Count, amount, int32(in.PaymentMethod), in.PaymentId).Error; err != nil {
			return err
		}
		var orderID int64
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&orderID).Error; err != nil {
			return err
		}
		entries, _ := json.Marshal(awards)
		if err := tx.Exec(`INSERT INTO infinite_records
			(tenant_id, request_id, pool_id, user_id, count, entries_json, status, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 1, NOW())`,
			tenant, in.RequestId, in.PoolId, in.UserId, in.Count, string(entries)).Error; err != nil {
			return err
		}
		for _, a := range awards {
			grantStatus := 0
			var grantedAt any
			if a.BoxTemplateID > 0 {
				grantStatus = 1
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
		order := orderRow{
			ID: orderID, RequestID: in.RequestId, PoolID: in.PoolId, UserID: in.UserId,
			Count: in.Count, AmountFen: amount, PaymentMethod: int32(in.PaymentMethod),
			Status: 4, PaymentID: in.PaymentId, CreatedAt: time.Now(), Awards: awards,
		}
		if err := saveOutbox(ctx, tx, tenant, "infinite.draw.completed:"+in.RequestId,
			in.RequestId, "infinite.draw.completed", order); err != nil {
			return err
		}
		out = &order
		return nil
	})
	if err != nil {
		if existing, e := s.loadOrder(ctx, s.db, tenant, in.RequestId); e == nil {
			return &infinitepb.OrderResponse{Order: toOrder(existing)}, nil
		}
		return nil, err
	}
	return &infinitepb.OrderResponse{Order: toOrder(out)}, nil
}

func addInfiniteBoxToWarehouse(ctx context.Context, tx *gorm.DB, tenant int64, requestID string, poolID, userID int64, a awardRow) error {
	var tpl struct {
		ExpiresDays int32  `gorm:"column:expires_days"`
		ImageURL    string `gorm:"column:image_url"`
	}
	res := tx.WithContext(ctx).Raw(`SELECT expires_days, image_url FROM box_templates
		WHERE tenant_id = ? AND id = ? AND status = 1`, tenant, a.BoxTemplateID).Scan(&tpl)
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
		VALUES (?, ?, 2, 'infinite', ?, ?, ?, ?, ?, 0, ?, ?, 1, 1, ?, NOW(), NOW())
		ON DUPLICATE KEY UPDATE id=id`,
		tenant, userID, requestID, sourceKey, poolID, a.PrizeIndex, a.BoxTemplateID,
		a.Name, tpl.ImageURL, expiresAt).Error
}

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
	q := `SELECT id, request_id, pool_id, user_id, count, amount_fen, payment_method, status, payment_id, created_at
		FROM infinite_orders WHERE tenant_id = ? AND user_id = ? AND status = 4`
	args := []any{tenant, in.UserId}
	if in.PoolId > 0 {
		q += " AND pool_id = ?"
		args = append(args, in.PoolId)
	}
	q += " ORDER BY created_at DESC LIMIT ? OFFSET ?"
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

func (s *Server) CreatePool(ctx context.Context, in *infinitepb.CreatePoolRequest) (*infinitepb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Name) == "" || in.PriceFen <= 0 || len(in.Prizes) == 0 {
		return nil, errInvalid
	}
	var poolID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO infinite_pools
			(tenant_id, name, status, price_fen, config_json, version, created_at, updated_at)
			VALUES (?, ?, 0, ?, ?, 1, NOW(), NOW())`,
			tenant, in.Name, in.PriceFen, defaultJSON(in.ConfigJson)).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&poolID).Error; err != nil {
			return err
		}
		if err := insertGroupsTx(ctx, tx, tenant, poolID, in.Groups); err != nil {
			return err
		}
		for _, p := range in.Prizes {
			stockMode := int32(p.StockMode)
			quantity := p.Quantity
			remaining := p.Remaining
			if stockMode == 2 {
				quantity, remaining = -1, -1
			} else if stockMode != 1 || quantity < 0 || remaining < 0 || remaining > quantity {
				return errInvalid
			}
			if p.PrizeKind == 5 && p.BoxTemplateId <= 0 {
				return errInvalid
			}
			if err := tx.Exec(`INSERT INTO infinite_prizes
				(tenant_id, pool_id, prize_index, name, grade, weight, stock_mode, quantity, remaining,
				 is_prize, prize_kind, cash_fen, points_amount, coupon_template_no, image_url, sku_id, box_template_id, group_code, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
				tenant, poolID, p.PrizeIndex, p.Name, p.Grade, p.Weight, stockMode, quantity, remaining,
				p.IsPrize, int32(p.PrizeKind), p.CashFen, p.PointsAmount, p.CouponTemplateNo, p.ImageUrl, p.SkuId, p.BoxTemplateId, p.GroupCode).Error; err != nil {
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

func (s *Server) UpdatePool(ctx context.Context, in *infinitepb.UpdatePoolRequest) (*infinitepb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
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
		if p.Status != 0 {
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
				stockMode := int32(prize.StockMode)
				quantity, remaining := prize.Quantity, prize.Remaining
				if stockMode == 2 {
					quantity, remaining = -1, -1
				} else if stockMode != 1 || quantity < 0 || remaining < 0 || remaining > quantity {
					return errInvalid
				}
				if prize.PrizeKind == 5 && prize.BoxTemplateId <= 0 {
					return errInvalid
				}
				if err := tx.Exec(`INSERT INTO infinite_prizes
					(tenant_id, pool_id, prize_index, name, grade, weight, stock_mode, quantity, remaining,
					 is_prize, prize_kind, cash_fen, points_amount, coupon_template_no, image_url, sku_id, box_template_id, group_code, created_at, updated_at)
					VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
					tenant, in.PoolId, prize.PrizeIndex, prize.Name, prize.Grade, prize.Weight, stockMode,
					quantity, remaining, prize.IsPrize, int32(prize.PrizeKind), prize.CashFen, prize.PointsAmount,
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

func (s *Server) PublishPool(ctx context.Context, in *infinitepb.PoolKeyRequest) (*infinitepb.PoolResponse, error) {
	resp, err := s.setStatus(ctx, in.PoolId, 0, 1)
	if err == nil {
		return resp, nil
	}
	// 已下架的赏池允许重新上架。
	return s.setStatus(ctx, in.PoolId, 2, 1)
}

func (s *Server) OfflinePool(ctx context.Context, in *infinitepb.PoolKeyRequest) (*infinitepb.PoolResponse, error) {
	return s.setStatus(ctx, in.PoolId, 1, 2)
}

func (s *Server) setStatus(ctx context.Context, poolID int64, from, to int32) (*infinitepb.PoolResponse, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	res := s.db.WithContext(ctx).Exec(`UPDATE infinite_pools
		SET status=?, version=version+1, published_at=IF(?=1, NOW(), published_at), updated_at=NOW()
		WHERE tenant_id=? AND id=? AND status=?`, to, to, tenant, poolID, from)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errConflict
	}
	return s.GetPool(ctx, &infinitepb.GetPoolRequest{PoolId: poolID})
}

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
		args = append(args, int32(in.Status)-1)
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

func (s *Server) loadPrizes(ctx context.Context, tenant, poolID int64) ([]prizeRow, error) {
	return s.loadPrizesTx(ctx, s.db, tenant, poolID)
}

func (s *Server) loadPrizesTx(ctx context.Context, tx *gorm.DB, tenant, poolID int64) ([]prizeRow, error) {
	var rows []prizeRow
	err := tx.WithContext(ctx).Raw(`SELECT id, pool_id, prize_index, name, grade, weight, stock_mode,
		quantity, remaining, is_prize, prize_kind, cash_fen, points_amount, coupon_template_no, image_url, sku_id, box_template_id, group_code
		FROM infinite_prizes WHERE tenant_id = ? AND pool_id = ? ORDER BY prize_index`, tenant, poolID).Scan(&rows).Error
	return rows, err
}

func (s *Server) loadGroups(ctx context.Context, tenant, poolID int64) ([]groupRow, error) {
	return s.loadGroupsTx(ctx, s.db, tenant, poolID)
}

func (s *Server) loadGroupsTx(ctx context.Context, tx *gorm.DB, tenant, poolID int64) ([]groupRow, error) {
	var rows []groupRow
	err := tx.WithContext(ctx).Raw(`SELECT id, group_code, name, weight, sort_order
		FROM infinite_prize_groups WHERE tenant_id = ? AND pool_id = ? ORDER BY sort_order, id`,
		tenant, poolID).Scan(&rows).Error
	return rows, err
}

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

func (s *Server) loadOrder(ctx context.Context, tx *gorm.DB, tenant int64, requestID string) (*orderRow, error) {
	var o orderRow
	res := tx.WithContext(ctx).Raw(`SELECT id, request_id, pool_id, user_id, count, amount_fen,
		payment_method, status, payment_id, created_at
		FROM infinite_orders WHERE tenant_id = ? AND request_id = ?`, tenant, requestID).Scan(&o)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, errNotFound
	}
	o.Awards, _ = s.loadAwards(ctx, tenant, requestID, o.UserID)
	return &o, nil
}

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

func drawPrizesGrouped(ctx context.Context, tx *gorm.DB, tenant int64, groups []groupRow, prizes []prizeRow, count int, requestID string, userID int64) ([]awardRow, error) {
	awards := make([]awardRow, 0, count)
	for unit := 1; unit <= count; unit++ {
		p, err := pickGroupedPrize(ctx, tx, tenant, groups, &prizes)
		if err != nil {
			return nil, err
		}
		awards = append(awards, awardRow{
			RequestID: requestID, PoolID: p.PoolID, UserID: userID, PrizeIndex: p.PrizeIndex,
			Unit: int32(unit), Name: p.Name, Grade: p.Grade, PrizeKind: p.PrizeKind,
			CashFen: p.CashFen, PointsAmount: p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo, ImageURL: p.ImageURL, SkuID: p.SkuID, BoxTemplateID: p.BoxTemplateID,
		})
	}
	return awards, nil
}

func pickGroupedPrize(ctx context.Context, tx *gorm.DB, tenant int64, groups []groupRow, prizes *[]prizeRow) (*prizeRow, error) {
	for attempt := 0; attempt <= len(groups)+len(*prizes)+5; attempt++ {
		eligible := make([]groupRow, 0, len(groups))
		var groupTotal int64
		for _, g := range groups {
			if g.Weight <= 0 {
				continue
			}
			for i := range *prizes {
				p := &(*prizes)[i]
				if p.GroupCode == g.GroupCode && prizeAvailable(p) {
					eligible = append(eligible, g)
					groupTotal += int64(g.Weight)
					break
				}
			}
		}
		if groupTotal <= 0 {
			return nil, errPrizeExhausted
		}
		r := rand.Int64N(groupTotal)
		groupCode := ""
		for _, g := range eligible {
			if r < int64(g.Weight) {
				groupCode = g.GroupCode
				break
			}
			r -= int64(g.Weight)
		}
		if groupCode == "" {
			continue
		}
		var prizeTotal int64
		for i := range *prizes {
			p := &(*prizes)[i]
			if p.GroupCode == groupCode && prizeAvailable(p) && p.Weight > 0 {
				prizeTotal += int64(p.Weight)
			}
		}
		if prizeTotal <= 0 {
			continue
		}
		r = rand.Int64N(prizeTotal)
		idx := -1
		for i := range *prizes {
			p := &(*prizes)[i]
			if p.GroupCode != groupCode || !prizeAvailable(p) || p.Weight <= 0 {
				continue
			}
			if r < int64(p.Weight) {
				idx = i
				break
			}
			r -= int64(p.Weight)
		}
		if idx < 0 {
			continue
		}
		p := &(*prizes)[idx]
		if p.StockMode == 1 {
			res := tx.WithContext(ctx).Exec(`UPDATE infinite_prizes SET remaining=remaining-1, updated_at=NOW()
				WHERE tenant_id=? AND id=? AND remaining>0`, tenant, p.ID)
			if res.Error != nil {
				return nil, res.Error
			}
			if res.RowsAffected != 1 {
				p.Remaining = 0
				continue
			}
			p.Remaining--
		}
		return p, nil
	}
	return nil, errPrizeExhausted
}

func prizeAvailable(p *prizeRow) bool {
	return p.StockMode == 2 || (p.StockMode == 1 && p.Remaining > 0)
}

func drawPrizes(ctx context.Context, tx *gorm.DB, tenant int64, prizes []prizeRow, count int, requestID string, userID int64) ([]awardRow, error) {
	available := make([]prizeRow, 0, len(prizes))
	for _, p := range prizes {
		if p.StockMode == 2 || (p.StockMode == 1 && p.Remaining > 0) {
			available = append(available, p)
		}
	}
	awards := make([]awardRow, 0, count)
	for unit := 1; unit <= count; unit++ {
		p, err := pickPrize(ctx, tx, tenant, &available)
		if err != nil {
			return nil, err
		}
		awards = append(awards, awardRow{
			RequestID: requestID, PoolID: p.PoolID, UserID: userID, PrizeIndex: p.PrizeIndex,
			Unit: int32(unit), Name: p.Name, Grade: p.Grade, PrizeKind: p.PrizeKind,
			CashFen: p.CashFen, PointsAmount: p.PointsAmount,
			CouponTemplateNo: p.CouponTemplateNo, ImageURL: p.ImageURL, SkuID: p.SkuID, BoxTemplateID: p.BoxTemplateID,
		})
	}
	return awards, nil
}

func pickPrize(ctx context.Context, tx *gorm.DB, tenant int64, prizes *[]prizeRow) (*prizeRow, error) {
	for attempt := 0; attempt <= len(*prizes)+5; attempt++ {
		if len(*prizes) == 0 {
			return nil, errPrizeExhausted
		}
		var total int64
		for _, p := range *prizes {
			if p.StockMode == 2 || p.Remaining > 0 {
				if p.Weight > 0 {
					total += int64(p.Weight)
				}
			}
		}
		idx := -1
		if total > 0 {
			r := rand.Int64N(total)
			for i := range *prizes {
				p := &(*prizes)[i]
				if p.Weight <= 0 || (p.StockMode == 1 && p.Remaining <= 0) {
					continue
				}
				w := int64(p.Weight)
				if r < w {
					idx = i
					break
				}
				r -= w
			}
		} else {
			for i := range *prizes {
				if (*prizes)[i].StockMode == 2 || (*prizes)[i].Remaining > 0 {
					idx = i
					break
				}
			}
		}
		if idx < 0 {
			return nil, errPrizeExhausted
		}
		p := &(*prizes)[idx]
		if p.StockMode == 1 {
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

func saveOutbox(ctx context.Context, tx *gorm.DB, tenant int64, key, aggregateID, eventType string, payload any) error {
	b, err := json.Marshal(payload)
	if err != nil {
		return err
	}
	return tx.WithContext(ctx).Exec(`INSERT INTO infinite_outbox_events
		(tenant_id, event_key, aggregate_id, event_type, payload, status, attempts, next_at, last_error, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, 0, 0, NOW(), '', NOW(), NOW())`,
		tenant, key, aggregateID, eventType, string(b)).Error
}

func toPool(p poolRow, prizes []prizeRow, groups []groupRow) *infinitepb.Pool {
	out := &infinitepb.Pool{
		Id: p.ID, Name: p.Name, Status: infinitepb.PoolStatus(p.Status + 1),
		PriceFen: p.PriceFen, ConfigJson: p.ConfigJSON, Version: p.Version,
		PublishedAt: unixPtr(p.PublishedAt), CreatedAt: p.CreatedAt.Unix(), UpdatedAt: p.UpdatedAt.Unix(),
	}
	var groupTotal int64
	for _, g := range groups {
		if g.Weight > 0 {
			groupTotal += int64(g.Weight)
		}
	}
	groupProbability := make(map[string]string, len(groups))
	for _, g := range groups {
		prob := ""
		if groupTotal > 0 && g.Weight > 0 {
			prob = fmt.Sprintf("%.2f%%", float64(g.Weight)*100/float64(groupTotal))
		}
		groupProbability[g.GroupCode] = prob
		out.Groups = append(out.Groups, &infinitepb.PrizeGroup{
			GroupCode: g.GroupCode, Name: g.Name, Weight: g.Weight,
			Probability: prob, SortOrder: g.SortOrder,
		})
	}
	innerTotal := make(map[string]int64)
	for _, prize := range prizes {
		if prize.Weight > 0 {
			innerTotal[prize.GroupCode] += int64(prize.Weight)
		}
	}
	for _, prize := range prizes {
		prob := ""
		if innerTotal[prize.GroupCode] > 0 && prize.Weight > 0 {
			prob = fmt.Sprintf("%.2f%%", float64(prize.Weight)*100/float64(innerTotal[prize.GroupCode]))
		}
		out.Prizes = append(out.Prizes, &infinitepb.Prize{
			PrizeIndex: prize.PrizeIndex, Name: prize.Name, Grade: prize.Grade,
			Weight: prize.Weight, StockMode: infinitepb.StockMode(prize.StockMode),
			Quantity: prize.Quantity, Remaining: prize.Remaining, IsPrize: prize.IsPrize,
			PrizeKind: infinitepb.PrizeKind(prize.PrizeKind), CashFen: prize.CashFen,
			PointsAmount: prize.PointsAmount, CouponTemplateNo: prize.CouponTemplateNo,
			ImageUrl: prize.ImageURL, SkuId: prize.SkuID,
			BoxTemplateId: prize.BoxTemplateID, GroupCode: prize.GroupCode,
			Probability: prob, GroupProbability: groupProbability[prize.GroupCode],
		})
	}
	return out
}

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

func infiniteOrderStatus(sqlStatus int32) infinitepb.OrderStatus {
	switch sqlStatus {
	case 3, 4:
		return infinitepb.OrderStatus_ORDER_STATUS_DRAWN
	case 5:
		return infinitepb.OrderStatus_ORDER_STATUS_GRANTED
	case 6:
		return infinitepb.OrderStatus_ORDER_STATUS_CLOSED
	case 7:
		return infinitepb.OrderStatus_ORDER_STATUS_EXPIRED
	case 8:
		return infinitepb.OrderStatus_ORDER_STATUS_REFUNDED
	case 9:
		return infinitepb.OrderStatus_ORDER_STATUS_FAILED
	default:
		return infinitepb.OrderStatus_ORDER_STATUS_CREATED
	}
}

func unixPtr(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.Unix()
}

func parseOffset(token string) int {
	var n int
	_, _ = fmt.Sscanf(token, "%d", &n)
	if n < 0 {
		return 0
	}
	return n
}

func defaultJSON(s string) string {
	if s == "" {
		return "{}"
	}
	return s
}
