package store

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

// 吉市挂售状态
const (
	MarketListingDraft       int32 = 1
	MarketListingOpen        int32 = 2
	MarketListingMatched     int32 = 3
	MarketListingSettling    int32 = 4
	MarketListingCompleted   int32 = 5
	MarketListingCancelled   int32 = 6
	MarketListingExpired     int32 = 7
	MarketListingAdminClosed int32 = 8
)

// 吉市报价状态
const (
	MarketOfferOpen      int32 = 1
	MarketOfferAccepted  int32 = 2
	MarketOfferRejected  int32 = 3
	MarketOfferWithdrawn int32 = 4
	MarketOfferExpired   int32 = 5
	MarketOfferFailed    int32 = 6
)

// 吉市成交状态
const (
	MarketTxCreated      int32 = 1
	MarketTxAssetsLocked int32 = 2
	MarketTxFundsHeld    int32 = 3
	MarketTxSettling     int32 = 4
	MarketTxCompleted    int32 = 5
	MarketTxCompensating int32 = 6
	MarketTxFailed       int32 = 7
)

// 吉市售后状态
const (
	MarketReturnPending   int32 = 1
	MarketReturnCompleted int32 = 2
	MarketReturnRejected  int32 = 3
)

type MarketConfig struct {
	BidMinBps int64 `gorm:"column:bid_min_bps"`
	BidMaxBps int64 `gorm:"column:bid_max_bps"`
}

type MarketItem struct {
	AssetID              int64  `gorm:"column:asset_id"`
	PurchaseSkuID        int64  `gorm:"-"` // not used
	SkuID                int64  `gorm:"column:sku_id"`
	Name                 string `gorm:"column:item_name"`
	ImageURL             string `gorm:"column:image_url"`
	AcquiredAtUnixMillis int64  `gorm:"-"`
	State                int32  `gorm:"-"`
	Channel              int32  `gorm:"-"`
}

type MarketListing struct {
	ID            int64        `gorm:"column:id"`
	TenantID      int64        `gorm:"column:tenant_id"`
	SellerUserID  int64        `gorm:"column:seller_user_id"`
	ListingType   int32        `gorm:"column:listing_type"`
	Status        int32        `gorm:"column:status"`
	PriceFen      int64        `gorm:"column:price_fen"`
	Currency      string       `gorm:"column:currency"`
	AllowBarter   bool         `gorm:"column:allow_barter"`
	Description   string       `gorm:"column:description"`
	ExpiresAt     time.Time    `gorm:"column:expires_at"`
	Version       int64        `gorm:"column:version"`
	CreatedAt     time.Time    `gorm:"column:created_at"`
	UpdatedAt     time.Time    `gorm:"column:updated_at"`
	OfferCount    int64        `gorm:"-"`
	Items         []MarketItem `gorm:"-"`
	BuyerUserID   int64        `gorm:"-"`
	DealPriceFen  int64        `gorm:"-"`
	TransactionID int64        `gorm:"-"`
	ReturnStatus  int32        `gorm:"-"`
}

type MarketOffer struct {
	ID          int64        `gorm:"column:id"`
	TenantID    int64        `gorm:"column:tenant_id"`
	ListingID   int64        `gorm:"column:listing_id"`
	BuyerUserID int64        `gorm:"column:buyer_user_id"`
	Status      int32        `gorm:"column:status"`
	CashFen     int64        `gorm:"column:cash_fen"`
	Currency    string       `gorm:"column:currency"`
	Version     int64        `gorm:"column:version"`
	CreatedAt   time.Time    `gorm:"column:created_at"`
	UpdatedAt   time.Time    `gorm:"column:updated_at"`
	Items       []MarketItem `gorm:"-"`
}

type MarketTransaction struct {
	ID           int64        `gorm:"column:id"`
	TenantID     int64        `gorm:"column:tenant_id"`
	ListingID    int64        `gorm:"column:listing_id"`
	OfferID      int64        `gorm:"column:offer_id"`
	SellerUserID int64        `gorm:"column:seller_user_id"`
	BuyerUserID  int64        `gorm:"column:buyer_user_id"`
	Status       int32        `gorm:"column:status"`
	CashFen      int64        `gorm:"column:cash_fen"`
	Description  string       `gorm:"column:description"`
	CreatedAt    time.Time    `gorm:"column:created_at"`
	UpdatedAt    time.Time    `gorm:"column:updated_at"`
	ListingItems []MarketItem `gorm:"-"`
	OfferItems   []MarketItem `gorm:"-"`
}

type MarketReturn struct {
	ID            int64     `gorm:"column:id"`
	TenantID      int64     `gorm:"column:tenant_id"`
	TransactionID int64     `gorm:"column:transaction_id"`
	ListingID     int64     `gorm:"column:listing_id"`
	SellerUserID  int64     `gorm:"column:seller_user_id"`
	BuyerUserID   int64     `gorm:"column:buyer_user_id"`
	Status        int32     `gorm:"column:status"`
	Reason        string    `gorm:"column:reason"`
	SellerReason  string    `gorm:"column:seller_reason"`
	CashFen       int64     `gorm:"column:cash_fen"`
	CreatedAt     time.Time `gorm:"column:created_at"`
	UpdatedAt     time.Time `gorm:"column:updated_at"`
}

type MarketListingDetail struct {
	Listing     *MarketListing
	Offers      []*MarketOffer
	Transaction *MarketTransaction
	Return      *MarketReturn
}

type MarketListingSummary struct {
	TotalCount     int64
	TradingCount   int64
	CompletedCount int64
	ClosedCount    int64
	ExpiredCount   int64
}

type AcceptOfferContext struct {
	Transaction *MarketTransaction
	Listing     *MarketListing
	Offer       *MarketOffer
}

type MarketListingFilter struct {
	SellerUserID int64
	BuyerUserID  int64
	Status       int32
	ListingType  int32
	ExcludeRobot bool
	StartDate    string
	EndDate      string
	Page         int
	PageSize     int
}

func (s *Store) marketTenant(ctx context.Context) (int64, error) {
	return tenantID(ctx)
}

func (s *Store) GetMarketConfig(ctx context.Context) (MarketConfig, error) {
	cfg := MarketConfig{BidMinBps: 7500, BidMaxBps: 12500}
	var row MarketConfig
	res := s.db.WithContext(ctx).Table("trade_market_config").
		Select("bid_min_bps, bid_max_bps").Where("id = 1").Limit(1).Find(&row)
	if res.Error != nil {
		return cfg, res.Error
	}
	if res.RowsAffected > 0 && row.BidMinBps > 0 && row.BidMaxBps >= row.BidMinBps {
		cfg = row
	}
	return cfg, nil
}

func (s *Store) SaveMarketConfig(ctx context.Context, minBps, maxBps int64) (MarketConfig, error) {
	if minBps <= 0 || maxBps < minBps || maxBps > 100000 {
		return MarketConfig{}, fmt.Errorf("%w: invalid bid range", ErrInvalid)
	}
	if err := s.db.WithContext(ctx).Exec(`INSERT INTO trade_market_config (id, bid_min_bps, bid_max_bps, updated_at)
		VALUES (1, ?, ?, NOW()) ON DUPLICATE KEY UPDATE bid_min_bps=VALUES(bid_min_bps),
		bid_max_bps=VALUES(bid_max_bps), updated_at=NOW()`, minBps, maxBps).Error; err != nil {
		return MarketConfig{}, err
	}
	return MarketConfig{BidMinBps: minBps, BidMaxBps: maxBps}, nil
}

func (s *Store) expireMarketListings(ctx context.Context, tenant int64) error {
	if err := s.db.WithContext(ctx).Exec(`UPDATE trade_market_listing
		SET status = ?, updated_at = NOW()
		WHERE tenant_id = ? AND status = ? AND expires_at <= NOW()`,
		MarketListingExpired, tenant, MarketListingOpen).Error; err != nil {
		return err
	}
	return s.db.WithContext(ctx).Exec(`UPDATE trade_market_offer o
		JOIN trade_market_listing l ON l.id = o.listing_id
		SET o.status = ?, o.updated_at = NOW()
		WHERE l.tenant_id = ? AND l.status = ? AND o.status = ?`,
		MarketOfferExpired, tenant, MarketListingExpired, MarketOfferOpen).Error
}

// ListActiveListingAssetIDs 返回用户当前处于挂售/成交中挂售单中的吉仓商品 ID。
func (s *Store) ListActiveListingAssetIDs(ctx context.Context, sellerUserID int64) (map[int64]bool, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	var ids []int64
	if err := s.db.WithContext(ctx).Table("trade_market_listing_asset AS la").
		Joins("JOIN trade_market_listing l ON l.id = la.listing_id").
		Where("l.tenant_id = ? AND l.seller_user_id = ? AND l.status IN ?",
			tenant, sellerUserID, []int32{MarketListingOpen, MarketListingMatched, MarketListingSettling}).
		Pluck("la.asset_id", &ids).Error; err != nil {
		return nil, err
	}
	out := make(map[int64]bool, len(ids))
	for _, id := range ids {
		out[id] = true
	}
	return out, nil
}

func (s *Store) assetIDsInActiveListings(tx *gorm.DB, tenant int64, assetIDs []int64) (int64, error) {
	if len(assetIDs) == 0 {
		return 0, nil
	}
	var count int64
	err := tx.Table("trade_market_listing_asset AS la").
		Joins("JOIN trade_market_listing l ON l.id = la.listing_id").
		Where("l.tenant_id = ? AND l.status IN ? AND la.asset_id IN ?",
			tenant, []int32{MarketListingOpen, MarketListingMatched, MarketListingSettling}, assetIDs).
		Distinct("l.id").Count(&count).Error
	return count, err
}

func uniqueAssetIDs(items []MarketItem) ([]int64, error) {
	if len(items) == 0 {
		return nil, fmt.Errorf("%w: assets required", ErrInvalid)
	}
	seen := make(map[int64]bool, len(items))
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		if item.AssetID <= 0 {
			return nil, fmt.Errorf("%w: invalid asset id", ErrInvalid)
		}
		if seen[item.AssetID] {
			return nil, fmt.Errorf("%w: duplicated asset", ErrInvalid)
		}
		seen[item.AssetID] = true
		ids = append(ids, item.AssetID)
	}
	return ids, nil
}

func (s *Store) CreateMarketListing(ctx context.Context, sellerUserID int64, listingType int32, priceFen int64, allowBarter bool, description string, items []MarketItem) (*MarketListing, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	if sellerUserID <= 0 {
		return nil, fmt.Errorf("%w: seller required", ErrInvalid)
	}
	if listingType < 1 || listingType > 4 {
		return nil, fmt.Errorf("%w: invalid listing type", ErrInvalid)
	}
	priceFen = clampPrice(priceFen)
	if listingType == 1 || listingType == 2 {
		if priceFen <= 0 {
			return nil, fmt.Errorf("%w: price required", ErrInvalid)
		}
		allowBarter = false
	}
	if listingType == 3 {
		priceFen = 0
		allowBarter = true
	}
	if listingType == 4 && priceFen <= 0 {
		return nil, fmt.Errorf("%w: price required", ErrInvalid)
	}
	description = strings.TrimSpace(description)
	if len([]rune(description)) > 300 {
		return nil, fmt.Errorf("%w: description too long", ErrInvalid)
	}
	ids, err := uniqueAssetIDs(items)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	expiresAt := now.Add(7 * 24 * time.Hour)
	if err := s.expireMarketListings(ctx, tenant); err != nil {
		return nil, err
	}
	var listingID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		active, err := s.assetIDsInActiveListings(tx, tenant, ids)
		if err != nil {
			return err
		}
		if active > 0 {
			return fmt.Errorf("%w: asset already listed", ErrConflict)
		}
		res := tx.Table("trade_market_listing").Create(map[string]any{
			"tenant_id": tenant, "seller_user_id": sellerUserID, "listing_type": listingType,
			"status": MarketListingOpen, "price_fen": priceFen, "currency": "CNY",
			"allow_barter": allowBarter, "description": description, "expires_at": expiresAt,
			"version": 1, "created_at": now, "updated_at": now,
		})
		if res.Error != nil {
			return res.Error
		}
		var id int64
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
			return err
		}
		listingID = id
		for _, item := range items {
			if err := tx.Table("trade_market_listing_asset").Create(map[string]any{
				"listing_id": id, "asset_id": item.AssetID, "sku_id": item.SkuID,
				"item_name": item.Name, "image_url": item.ImageURL, "created_at": now,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.GetMarketListing(ctx, listingID, sellerUserID)
}

func clampPrice(price int64) int64 {
	if price < 0 {
		return 0
	}
	return price
}

func (s *Store) loadListingItems(ctx context.Context, db *gorm.DB, listingIDs []int64) (map[int64][]MarketItem, error) {
	out := make(map[int64][]MarketItem, len(listingIDs))
	if len(listingIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		ListingID int64  `gorm:"column:listing_id"`
		AssetID   int64  `gorm:"column:asset_id"`
		SkuID     int64  `gorm:"column:sku_id"`
		ItemName  string `gorm:"column:item_name"`
		ImageURL  string `gorm:"column:image_url"`
	}
	if err := db.WithContext(ctx).Table("trade_market_listing_asset").
		Select("listing_id, asset_id, sku_id, item_name, image_url").
		Where("listing_id IN ?", listingIDs).Order("listing_id, asset_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ListingID] = append(out[row.ListingID], MarketItem{
			AssetID: row.AssetID, SkuID: row.SkuID, Name: row.ItemName, ImageURL: row.ImageURL,
		})
	}
	return out, nil
}

func (s *Store) loadOfferItems(ctx context.Context, db *gorm.DB, offerIDs []int64) (map[int64][]MarketItem, error) {
	out := make(map[int64][]MarketItem, len(offerIDs))
	if len(offerIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		OfferID  int64  `gorm:"column:offer_id"`
		AssetID  int64  `gorm:"column:asset_id"`
		SkuID    int64  `gorm:"column:sku_id"`
		ItemName string `gorm:"column:item_name"`
		ImageURL string `gorm:"column:image_url"`
	}
	if err := db.WithContext(ctx).Table("trade_market_offer_asset").
		Select("offer_id, asset_id, sku_id, item_name, image_url").
		Where("offer_id IN ?", offerIDs).Order("offer_id, asset_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.OfferID] = append(out[row.OfferID], MarketItem{
			AssetID: row.AssetID, SkuID: row.SkuID, Name: row.ItemName, ImageURL: row.ImageURL,
		})
	}
	return out, nil
}

func (s *Store) loadListingOfferCounts(ctx context.Context, db *gorm.DB, listingIDs []int64) (map[int64]int64, error) {
	out := make(map[int64]int64, len(listingIDs))
	if len(listingIDs) == 0 {
		return out, nil
	}
	var rows []struct {
		ListingID int64 `gorm:"column:listing_id"`
		Count     int64 `gorm:"column:cnt"`
	}
	if err := db.WithContext(ctx).Table("trade_market_offer").
		Select("listing_id, COUNT(DISTINCT buyer_user_id) AS cnt").
		Where("listing_id IN ?", listingIDs).Group("listing_id").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		out[row.ListingID] = row.Count
	}
	return out, nil
}

func (s *Store) GetMarketListing(ctx context.Context, listingID, viewerUserID int64) (*MarketListing, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	if listingID <= 0 {
		return nil, fmt.Errorf("%w: listing id required", ErrInvalid)
	}
	if err := s.expireMarketListings(ctx, tenant); err != nil {
		return nil, err
	}
	var row MarketListing
	res := s.db.WithContext(ctx).Table("trade_market_listing").
		Where("tenant_id = ? AND id = ?", tenant, listingID).Limit(1).Find(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	items, err := s.loadListingItems(ctx, s.db, []int64{row.ID})
	if err != nil {
		return nil, err
	}
	row.Items = items[row.ID]
	if row.Items == nil {
		row.Items = []MarketItem{}
	}
	counts, err := s.loadListingOfferCounts(ctx, s.db, []int64{row.ID})
	if err != nil {
		return nil, err
	}
	row.OfferCount = counts[row.ID]
	var tx struct {
		ID          int64
		OfferID     int64
		BuyerUserID int64
		CashFen     int64
	}
	if err := s.db.WithContext(ctx).Table("trade_market_transaction").
		Select("id, offer_id, buyer_user_id, cash_fen").
		Where("tenant_id = ? AND listing_id = ?", tenant, listingID).
		Limit(1).Find(&tx).Error; err == nil && tx.ID > 0 {
		row.TransactionID = tx.ID
		row.BuyerUserID = tx.BuyerUserID
		row.DealPriceFen = tx.CashFen
	}
	return &row, nil
}

func (s *Store) ListMarketListings(ctx context.Context, scope string, viewerUserID int64, keyword, sort string, page, pageSize int) ([]*MarketListing, int64, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, 0, err
	}
	if err := s.expireMarketListings(ctx, tenant); err != nil {
		return nil, 0, err
	}
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	base := s.db.WithContext(ctx).Table("trade_market_listing AS l").Where("l.tenant_id = ?", tenant)
	switch strings.ToLower(strings.TrimSpace(scope)) {
	case "mine":
		if viewerUserID <= 0 {
			return nil, 0, fmt.Errorf("%w: viewer required", ErrInvalid)
		}
		base = base.Where("l.seller_user_id = ?", viewerUserID)
	case "participated":
		if viewerUserID <= 0 {
			return nil, 0, fmt.Errorf("%w: viewer required", ErrInvalid)
		}
		base = base.Where(`(l.seller_user_id = ? OR EXISTS (SELECT 1 FROM trade_market_offer o WHERE o.listing_id = l.id AND o.buyer_user_id = ?)
			OR EXISTS (SELECT 1 FROM trade_market_transaction t WHERE t.listing_id = l.id AND t.buyer_user_id = ?))`,
			viewerUserID, viewerUserID, viewerUserID)
	default:
		base = base.Where("l.status IN ?", []int32{MarketListingOpen, MarketListingMatched, MarketListingSettling, MarketListingCompleted})
	}
	keyword = strings.TrimSpace(keyword)
	if keyword != "" {
		like := "%" + keyword + "%"
		base = base.Where(`(l.description LIKE ? OR EXISTS (SELECT 1 FROM trade_market_listing_asset la WHERE la.listing_id=l.id AND la.item_name LIKE ?))`, like, like)
	}
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	order := "l.created_at DESC, l.id DESC"
	switch strings.ToLower(strings.TrimSpace(sort)) {
	case "price_asc":
		order = "l.price_fen ASC, l.id DESC"
	case "price_desc":
		order = "l.price_fen DESC, l.id DESC"
	case "hot":
		order = "(SELECT COUNT(*) FROM trade_market_offer o WHERE o.listing_id=l.id) DESC, l.created_at DESC, l.id DESC"
	}
	var rows []*MarketListing
	if err := base.Select(`l.id, l.tenant_id, l.seller_user_id, l.listing_type, l.status, l.price_fen,
		l.currency, l.allow_barter, l.description, l.expires_at, l.version, l.created_at, l.updated_at`).
		Order(order).Offset((page - 1) * pageSize).Limit(pageSize).Scan(&rows).Error; err != nil {
		return nil, 0, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	items, err := s.loadListingItems(ctx, s.db, ids)
	if err != nil {
		return nil, 0, err
	}
	counts, err := s.loadListingOfferCounts(ctx, s.db, ids)
	if err != nil {
		return nil, 0, err
	}
	for _, row := range rows {
		row.Items = items[row.ID]
		if row.Items == nil {
			row.Items = []MarketItem{}
		}
		row.OfferCount = counts[row.ID]
	}
	return rows, total, nil
}

func (s *Store) CancelMarketListing(ctx context.Context, listingID, sellerUserID int64) (*MarketListing, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row MarketListing
		res := tx.Table("trade_market_listing").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ?", tenant, listingID).Limit(1).Find(&row)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if row.SellerUserID != sellerUserID {
			return fmt.Errorf("%w: forbidden", ErrInvalid)
		}
		if row.Status == MarketListingCancelled {
			return nil
		}
		if row.Status != MarketListingOpen {
			return fmt.Errorf("%w: listing not open", ErrConflict)
		}
		if err := tx.Table("trade_market_listing").Where("tenant_id = ? AND id = ?", tenant, listingID).
			Updates(map[string]any{"status": MarketListingCancelled, "version": gorm.Expr("version + 1"), "updated_at": time.Now()}).Error; err != nil {
			return err
		}
		return tx.Table("trade_market_offer").
			Where("tenant_id = ? AND listing_id = ? AND status = ?", tenant, listingID, MarketOfferOpen).
			Updates(map[string]any{"status": MarketOfferWithdrawn, "updated_at": time.Now()}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.GetMarketListing(ctx, listingID, sellerUserID)
}

func bidRange(askingFen, minBps, maxBps int64) (int64, int64) {
	if askingFen <= 0 {
		return 0, 0
	}
	minFen := (askingFen*minBps + 9999) / 10000
	maxFen := (askingFen * maxBps) / 10000
	if minFen < 1 {
		minFen = 1
	}
	if maxFen < minFen {
		maxFen = minFen
	}
	return minFen, maxFen
}

func (s *Store) CreateMarketOffer(ctx context.Context, listingID, buyerUserID, cashFen int64, items []MarketItem) (*MarketOffer, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	if buyerUserID <= 0 {
		return nil, fmt.Errorf("%w: buyer required", ErrInvalid)
	}
	if cashFen < 0 {
		return nil, fmt.Errorf("%w: invalid cash amount", ErrInvalid)
	}
	if len(items) > 0 {
		if _, err := uniqueAssetIDs(items); err != nil {
			return nil, err
		}
	}
	if err := s.expireMarketListings(ctx, tenant); err != nil {
		return nil, err
	}
	cfg, err := s.GetMarketConfig(ctx)
	if err != nil {
		return nil, err
	}
	var offerID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var listing MarketListing
		res := tx.Table("trade_market_listing").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ?", tenant, listingID).Limit(1).Find(&listing)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if listing.Status != MarketListingOpen {
			return fmt.Errorf("%w: listing not open", ErrConflict)
		}
		if listing.SellerUserID == buyerUserID {
			return fmt.Errorf("%w: cannot offer own listing", ErrInvalid)
		}
		minFen, maxFen := bidRange(listing.PriceFen, cfg.BidMinBps, cfg.BidMaxBps)
		switch listing.ListingType {
		case 1:
			if len(items) > 0 {
				return fmt.Errorf("%w: does not allow barter", ErrInvalid)
			}
			if cashFen != listing.PriceFen {
				return fmt.Errorf("%w: fixed price offer must equal asking price", ErrInvalid)
			}
		case 2:
			if len(items) > 0 {
				return fmt.Errorf("%w: does not allow barter", ErrInvalid)
			}
			if cashFen <= 0 {
				return fmt.Errorf("%w: cash offer required", ErrInvalid)
			}
			if cashFen < minFen || cashFen > maxFen {
				return fmt.Errorf("%w: bid out of range", ErrInvalid)
			}
		case 3:
			if cashFen != 0 {
				return fmt.Errorf("%w: cash not allowed", ErrInvalid)
			}
			if len(items) == 0 {
				return fmt.Errorf("%w: barter assets required", ErrInvalid)
			}
		case 4:
			if len(items) == 0 {
				return fmt.Errorf("%w: barter assets required", ErrInvalid)
			}
			if cashFen > 0 && listing.PriceFen > 0 && (cashFen < minFen || cashFen > maxFen) {
				return fmt.Errorf("%w: bid out of range", ErrInvalid)
			}
		default:
			return fmt.Errorf("%w: invalid listing type", ErrInvalid)
		}
		if !listing.AllowBarter && listing.ListingType != 3 && listing.ListingType != 4 && len(items) > 0 {
			return fmt.Errorf("%w: does not allow barter", ErrInvalid)
		}
		now := time.Now()
		ins := tx.Table("trade_market_offer").Create(map[string]any{
			"tenant_id": tenant, "listing_id": listingID, "buyer_user_id": buyerUserID,
			"status": MarketOfferOpen, "cash_fen": cashFen, "currency": "CNY",
			"version": 1, "created_at": now, "updated_at": now,
		})
		if ins.Error != nil {
			return ins.Error
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&offerID).Error; err != nil {
			return err
		}
		for _, item := range items {
			if err := tx.Table("trade_market_offer_asset").Create(map[string]any{
				"offer_id": offerID, "asset_id": item.AssetID, "sku_id": item.SkuID,
				"item_name": item.Name, "image_url": item.ImageURL, "created_at": now,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	offers, err := s.loadMarketOffersByIDs(ctx, []int64{offerID})
	if err != nil {
		return nil, err
	}
	if len(offers) == 0 {
		return nil, ErrNotFound
	}
	return offers[0], nil
}

func (s *Store) loadMarketOffersByIDs(ctx context.Context, offerIDs []int64) ([]*MarketOffer, error) {
	if len(offerIDs) == 0 {
		return []*MarketOffer{}, nil
	}
	var rows []*MarketOffer
	if err := s.db.WithContext(ctx).Table("trade_market_offer").
		Select("id, tenant_id, listing_id, buyer_user_id, status, cash_fen, currency, version, created_at, updated_at").
		Where("id IN ?", offerIDs).Order("id DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	items, err := s.loadOfferItems(ctx, s.db, offerIDs)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		row.Items = items[row.ID]
		if row.Items == nil {
			row.Items = []MarketItem{}
		}
	}
	return rows, nil
}

func (s *Store) ListMarketOffers(ctx context.Context, listingID, viewerUserID int64) ([]*MarketOffer, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.expireMarketListings(ctx, tenant); err != nil {
		return nil, err
	}
	var exists int64
	if err := s.db.WithContext(ctx).Table("trade_market_listing").
		Where("tenant_id = ? AND id = ?", tenant, listingID).Count(&exists).Error; err != nil {
		return nil, err
	}
	if exists == 0 {
		return nil, ErrNotFound
	}
	var rows []*MarketOffer
	if err := s.db.WithContext(ctx).Table("trade_market_offer").
		Select("id, tenant_id, listing_id, buyer_user_id, status, cash_fen, currency, version, created_at, updated_at").
		Where("tenant_id = ? AND listing_id = ?", tenant, listingID).Order("id DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	items, err := s.loadOfferItems(ctx, s.db, ids)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		row.Items = items[row.ID]
		if row.Items == nil {
			row.Items = []MarketItem{}
		}
	}
	return rows, nil
}

func (s *Store) PrepareAcceptOffer(ctx context.Context, listingID, offerID, sellerUserID int64) (*AcceptOfferContext, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	if err := s.expireMarketListings(ctx, tenant); err != nil {
		return nil, err
	}
	var txRow *MarketTransaction
	var listingRow *MarketListing
	var offerRow *MarketOffer
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing MarketTransaction
		res := tx.Table("trade_market_transaction").Where("tenant_id = ? AND offer_id = ?", tenant, offerID).Limit(1).Find(&existing)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected > 0 {
			if existing.ListingID != listingID || existing.SellerUserID != sellerUserID {
				return fmt.Errorf("%w: offer already processed", ErrConflict)
			}
			txRow = &existing
			return nil
		}
		var listing MarketListing
		res = tx.Table("trade_market_listing").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ?", tenant, listingID).Limit(1).Find(&listing)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if listing.SellerUserID != sellerUserID {
			return fmt.Errorf("%w: forbidden", ErrInvalid)
		}
		if listing.Status != MarketListingOpen {
			return fmt.Errorf("%w: listing not open", ErrConflict)
		}
		var offer MarketOffer
		res = tx.Table("trade_market_offer").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ? AND listing_id = ?", tenant, offerID, listingID).Limit(1).Find(&offer)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if offer.Status != MarketOfferOpen {
			return fmt.Errorf("%w: offer not open", ErrConflict)
		}
		if offer.BuyerUserID == sellerUserID {
			return fmt.Errorf("%w: cannot accept own offer", ErrInvalid)
		}
		now := time.Now()
		if err := tx.Table("trade_market_listing").Where("tenant_id = ? AND id = ?", tenant, listingID).
			Updates(map[string]any{"status": MarketListingSettling, "version": gorm.Expr("version + 1"), "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Table("trade_market_offer").Where("tenant_id = ? AND id = ?", tenant, offerID).
			Updates(map[string]any{"status": MarketOfferAccepted, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Table("trade_market_offer").
			Where("tenant_id = ? AND listing_id = ? AND id <> ? AND status = ?", tenant, listingID, offerID, MarketOfferOpen).
			Updates(map[string]any{"status": MarketOfferRejected, "updated_at": now}).Error; err != nil {
			return err
		}
		ins := tx.Table("trade_market_transaction").Create(map[string]any{
			"tenant_id": tenant, "listing_id": listingID, "offer_id": offerID,
			"seller_user_id": sellerUserID, "buyer_user_id": offer.BuyerUserID,
			"status": MarketTxSettling, "cash_fen": offer.CashFen,
			"description": listing.Description, "created_at": now, "updated_at": now,
		})
		if ins.Error != nil {
			return ins.Error
		}
		var id int64
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
			return err
		}
		txRow = &MarketTransaction{
			ID: id, TenantID: tenant, ListingID: listingID, OfferID: offerID,
			SellerUserID: sellerUserID, BuyerUserID: offer.BuyerUserID, Status: MarketTxSettling,
			CashFen: offer.CashFen, Description: listing.Description, CreatedAt: now, UpdatedAt: now,
		}
		listingRow = &listing
		offerRow = &offer
		return nil
	})
	if err != nil {
		return nil, err
	}
	if txRow == nil {
		return nil, ErrNotFound
	}
	if listingRow == nil {
		// idempotent replay: load current listing/offer for context
		listing, err := s.GetMarketListing(ctx, listingID, sellerUserID)
		if err != nil {
			return nil, err
		}
		offers, err := s.loadMarketOffersByIDs(ctx, []int64{offerID})
		if err != nil {
			return nil, err
		}
		if len(offers) == 0 {
			return nil, ErrNotFound
		}
		listingRow, offerRow = listing, offers[0]
	} else {
		items, err := s.loadListingItems(ctx, s.db, []int64{listingID})
		if err != nil {
			return nil, err
		}
		listingRow.Items = items[listingID]
		offers, err := s.loadMarketOffersByIDs(ctx, []int64{offerID})
		if err != nil {
			return nil, err
		}
		if len(offers) > 0 {
			offerRow = offers[0]
		}
	}
	detail, err := s.loadMarketTransaction(ctx, txRow.ID)
	if err != nil {
		if items, loadErr := s.loadListingItems(ctx, s.db, []int64{listingID}); loadErr == nil {
			txRow.ListingItems = items[listingID]
		}
		if items, loadErr := s.loadOfferItems(ctx, s.db, []int64{offerID}); loadErr == nil {
			txRow.OfferItems = items[offerID]
		}
		detail = txRow
	}
	return &AcceptOfferContext{Transaction: detail, Listing: listingRow, Offer: offerRow}, nil
}

func (s *Store) AbortAcceptOffer(ctx context.Context, txID, listingID, offerID int64) error {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return err
	}
	return s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		now := time.Now()
		if err := tx.Exec("DELETE FROM trade_market_transaction WHERE tenant_id = ? AND id = ? AND status <> ?",
			tenant, txID, MarketTxCompleted).Error; err != nil {
			return err
		}
		if err := tx.Table("trade_market_listing").
			Where("tenant_id = ? AND id = ? AND status = ?", tenant, listingID, MarketListingSettling).
			Updates(map[string]any{"status": MarketListingOpen, "version": gorm.Expr("version + 1"), "updated_at": now}).Error; err != nil {
			return err
		}
		return tx.Table("trade_market_offer").
			Where("tenant_id = ? AND id = ? AND status = ?", tenant, offerID, MarketOfferAccepted).
			Updates(map[string]any{"status": MarketOfferOpen, "updated_at": now}).Error
	})
}

func (s *Store) CompleteAcceptOffer(ctx context.Context, txID int64) (*MarketTransaction, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	var out *MarketTransaction
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row MarketTransaction
		res := tx.Table("trade_market_transaction").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ?", tenant, txID).Limit(1).Find(&row)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if row.Status == MarketTxCompleted {
			out = &row
			return nil
		}
		if row.Status != MarketTxSettling && row.Status != MarketTxFundsHeld && row.Status != MarketTxAssetsLocked && row.Status != MarketTxCreated {
			return fmt.Errorf("%w: transaction state conflict", ErrConflict)
		}
		now := time.Now()
		if err := tx.Table("trade_market_transaction").Where("tenant_id = ? AND id = ?", tenant, txID).
			Updates(map[string]any{"status": MarketTxCompleted, "updated_at": now}).Error; err != nil {
			return err
		}
		if err := tx.Table("trade_market_listing").
			Where("tenant_id = ? AND id = ? AND status IN ?", tenant, row.ListingID,
				[]int32{MarketListingSettling, MarketListingMatched}).
			Updates(map[string]any{"status": MarketListingCompleted, "version": gorm.Expr("version + 1"), "updated_at": now}).Error; err != nil {
			return err
		}
		row.Status = MarketTxCompleted
		row.UpdatedAt = now
		out = &row
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.loadMarketTransaction(ctx, out.ID)
}

func (s *Store) loadMarketTransaction(ctx context.Context, txID int64) (*MarketTransaction, error) {
	var row MarketTransaction
	res := s.db.WithContext(ctx).Table("trade_market_transaction").
		Where("id = ?", txID).Limit(1).Find(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	items, err := s.loadListingItems(ctx, s.db, []int64{row.ListingID})
	if err != nil {
		return nil, err
	}
	row.ListingItems = items[row.ListingID]
	if row.ListingItems == nil {
		row.ListingItems = []MarketItem{}
	}
	offerItems, err := s.loadOfferItems(ctx, s.db, []int64{row.OfferID})
	if err != nil {
		return nil, err
	}
	row.OfferItems = offerItems[row.OfferID]
	if row.OfferItems == nil {
		row.OfferItems = []MarketItem{}
	}
	return &row, nil
}

func (s *Store) ListMarketTransactions(ctx context.Context, viewerUserID int64) ([]*MarketTransaction, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	if viewerUserID <= 0 {
		return nil, fmt.Errorf("%w: viewer required", ErrInvalid)
	}
	var rows []*MarketTransaction
	if err := s.db.WithContext(ctx).Table("trade_market_transaction").
		Where("tenant_id = ? AND (seller_user_id = ? OR buyer_user_id = ?)", tenant, viewerUserID, viewerUserID).
		Order("id DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	for _, row := range rows {
		items, err := s.loadListingItems(ctx, s.db, []int64{row.ListingID})
		if err != nil {
			return nil, err
		}
		row.ListingItems = items[row.ListingID]
		if row.ListingItems == nil {
			row.ListingItems = []MarketItem{}
		}
		offerItems, err := s.loadOfferItems(ctx, s.db, []int64{row.OfferID})
		if err != nil {
			return nil, err
		}
		row.OfferItems = offerItems[row.OfferID]
		if row.OfferItems == nil {
			row.OfferItems = []MarketItem{}
		}
	}
	return rows, nil
}

func (s *Store) GetMarketTransaction(ctx context.Context, transactionID, viewerUserID int64) (*MarketTransaction, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.loadMarketTransaction(ctx, transactionID)
	if err != nil {
		return nil, err
	}
	if row.TenantID != tenant {
		return nil, ErrNotFound
	}
	if viewerUserID > 0 && row.SellerUserID != viewerUserID && row.BuyerUserID != viewerUserID {
		return nil, fmt.Errorf("%w: forbidden", ErrInvalid)
	}
	return row, nil
}

func (s *Store) loadMarketReturn(ctx context.Context, returnID int64) (*MarketReturn, error) {
	var row MarketReturn
	res := s.db.WithContext(ctx).Table("trade_market_return").Where("id = ?", returnID).Limit(1).Find(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &row, nil
}

func (s *Store) ApplyMarketReturn(ctx context.Context, transactionID, buyerUserID int64, reason string) (*MarketReturn, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	reason = strings.TrimSpace(reason)
	if len([]rune(reason)) > 200 {
		return nil, fmt.Errorf("%w: reason too long", ErrInvalid)
	}
	var out *MarketReturn
	var createdID int64
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var tr MarketTransaction
		res := tx.Table("trade_market_transaction").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ?", tenant, transactionID).Limit(1).Find(&tr)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if tr.BuyerUserID != buyerUserID {
			return fmt.Errorf("%w: forbidden", ErrInvalid)
		}
		if tr.Status != MarketTxCompleted {
			return fmt.Errorf("%w: transaction not completed", ErrConflict)
		}
		var existing MarketReturn
		res = tx.Table("trade_market_return").Where("tenant_id = ? AND transaction_id = ?", tenant, transactionID).Limit(1).Find(&existing)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected > 0 {
			out = &existing
			return nil
		}
		now := time.Now()
		if err := tx.Table("trade_market_return").Create(map[string]any{
			"tenant_id": tenant, "transaction_id": transactionID, "listing_id": tr.ListingID,
			"seller_user_id": tr.SellerUserID, "buyer_user_id": tr.BuyerUserID,
			"status": MarketReturnPending, "reason": reason, "seller_reason": "",
			"cash_fen": tr.CashFen, "created_at": now, "updated_at": now,
		}).Error; err != nil {
			return err
		}
		var id int64
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&id).Error; err != nil {
			return err
		}
		createdID = id
		return nil
	})
	if err != nil {
		return nil, err
	}
	if out != nil {
		return out, nil
	}
	return s.loadMarketReturn(ctx, createdID)
}

func (s *Store) ListMarketReturns(ctx context.Context, viewerUserID int64) ([]*MarketReturn, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	if viewerUserID <= 0 {
		return nil, fmt.Errorf("%w: viewer required", ErrInvalid)
	}
	var rows []*MarketReturn
	if err := s.db.WithContext(ctx).Table("trade_market_return").
		Where("tenant_id = ? AND (seller_user_id = ? OR buyer_user_id = ?)", tenant, viewerUserID, viewerUserID).
		Order("id DESC").Scan(&rows).Error; err != nil {
		return nil, err
	}
	return rows, nil
}

func (s *Store) GetMarketReturn(ctx context.Context, returnID, viewerUserID int64) (*MarketReturn, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	row, err := s.loadMarketReturn(ctx, returnID)
	if err != nil {
		return nil, err
	}
	if row.TenantID != tenant {
		return nil, ErrNotFound
	}
	if viewerUserID > 0 && row.SellerUserID != viewerUserID && row.BuyerUserID != viewerUserID {
		return nil, fmt.Errorf("%w: forbidden", ErrInvalid)
	}
	return row, nil
}

func (s *Store) ReviewMarketReturn(ctx context.Context, returnID, sellerUserID int64, approve bool, reason string) (*MarketReturn, *MarketTransaction, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, nil, err
	}
	reason = strings.TrimSpace(reason)
	if len([]rune(reason)) > 200 {
		return nil, nil, fmt.Errorf("%w: reason too long", ErrInvalid)
	}
	var row MarketReturn
	var tr *MarketTransaction
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Table("trade_market_return").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ?", tenant, returnID).Limit(1).Find(&row)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if row.SellerUserID != sellerUserID {
			return fmt.Errorf("%w: forbidden", ErrInvalid)
		}
		if approve && row.Status != MarketReturnPending && row.Status != MarketReturnCompleted {
			return fmt.Errorf("%w: return already processed", ErrConflict)
		}
		if !approve && row.Status != MarketReturnPending && row.Status != MarketReturnRejected {
			return fmt.Errorf("%w: return already processed", ErrConflict)
		}
		now := time.Now()
		next := MarketReturnRejected
		if approve {
			next = MarketReturnCompleted
		}
		if row.Status != next || row.SellerReason != reason {
			if err := tx.Table("trade_market_return").Where("tenant_id = ? AND id = ?", tenant, returnID).
				Updates(map[string]any{"status": next, "seller_reason": reason, "updated_at": now}).Error; err != nil {
				return err
			}
			row.Status = next
			row.SellerReason = reason
			row.UpdatedAt = now
		}
		t, loadErr := s.loadMarketTransactionTx(ctx, tx, row.TransactionID)
		if loadErr != nil {
			return loadErr
		}
		tr = t
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	return &row, tr, nil
}

func (s *Store) loadMarketTransactionTx(ctx context.Context, tx *gorm.DB, txID int64) (*MarketTransaction, error) {
	var row MarketTransaction
	res := tx.WithContext(ctx).Table("trade_market_transaction").Where("id = ?", txID).Limit(1).Find(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	items, err := s.loadListingItems(ctx, tx, []int64{row.ListingID})
	if err != nil {
		return nil, err
	}
	row.ListingItems = items[row.ListingID]
	if row.ListingItems == nil {
		row.ListingItems = []MarketItem{}
	}
	offerItems, err := s.loadOfferItems(ctx, tx, []int64{row.OfferID})
	if err != nil {
		return nil, err
	}
	row.OfferItems = offerItems[row.OfferID]
	if row.OfferItems == nil {
		row.OfferItems = []MarketItem{}
	}
	return &row, nil
}

func (s *Store) AdminCloseMarketListing(ctx context.Context, listingID int64, reason string) (*MarketListingDetail, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	_ = reason
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var row MarketListing
		res := tx.Table("trade_market_listing").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND id = ?", tenant, listingID).Limit(1).Find(&row)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return ErrNotFound
		}
		if row.Status == MarketListingAdminClosed {
			return nil
		}
		if row.Status != MarketListingOpen && row.Status != MarketListingMatched {
			return fmt.Errorf("%w: listing not closable", ErrConflict)
		}
		now := time.Now()
		if err := tx.Table("trade_market_listing").Where("tenant_id = ? AND id = ?", tenant, listingID).
			Updates(map[string]any{"status": MarketListingAdminClosed, "version": gorm.Expr("version + 1"), "updated_at": now}).Error; err != nil {
			return err
		}
		return tx.Table("trade_market_offer").
			Where("tenant_id = ? AND listing_id = ? AND status = ?", tenant, listingID, MarketOfferOpen).
			Updates(map[string]any{"status": MarketOfferRejected, "updated_at": now}).Error
	})
	if err != nil {
		return nil, err
	}
	return s.AdminGetMarketListing(ctx, listingID)
}

func (s *Store) AdminListMarketListings(ctx context.Context, filter MarketListingFilter) ([]*MarketListing, int64, MarketListingSummary, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, 0, MarketListingSummary{}, err
	}
	if err := s.expireMarketListings(ctx, tenant); err != nil {
		return nil, 0, MarketListingSummary{}, err
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.PageSize <= 0 {
		filter.PageSize = 15
	}
	if filter.PageSize > 100 {
		filter.PageSize = 100
	}
	build := func() *gorm.DB {
		q := s.db.WithContext(ctx).Table("trade_market_listing AS l").Where("l.tenant_id = ?", tenant)
		if filter.SellerUserID > 0 {
			q = q.Where("CAST(l.seller_user_id AS CHAR) LIKE ?", "%"+strconv.FormatInt(filter.SellerUserID, 10)+"%")
		}
		if filter.BuyerUserID > 0 {
			like := "%" + strconv.FormatInt(filter.BuyerUserID, 10) + "%"
			q = q.Where(`(EXISTS (SELECT 1 FROM trade_market_offer o WHERE o.listing_id=l.id AND CAST(o.buyer_user_id AS CHAR) LIKE ?)
				OR EXISTS (SELECT 1 FROM trade_market_transaction t WHERE t.listing_id=l.id AND CAST(t.buyer_user_id AS CHAR) LIKE ?))`, like, like)
		}
		if filter.Status != 0 {
			if filter.Status == 6 {
				q = q.Where("l.status IN ?", []int32{6, 8})
			} else {
				q = q.Where("l.status = ?", filter.Status)
			}
		}
		if filter.ListingType != 0 {
			q = q.Where("l.listing_type = ?", filter.ListingType)
		}
		if filter.ExcludeRobot {
			q = q.Where("l.seller_user_id NOT IN ?", []int64{1000004, 1000005, 1000006, 1000007})
		}
		if start := strings.TrimSpace(filter.StartDate); start != "" {
			if t, parseErr := time.Parse("2006-01-02", start); parseErr == nil {
				q = q.Where("l.created_at >= ?", t.UTC())
			}
		}
		if end := strings.TrimSpace(filter.EndDate); end != "" {
			if t, parseErr := time.Parse("2006-01-02", end); parseErr == nil {
				q = q.Where("l.created_at < ?", t.UTC().Add(24*time.Hour))
			}
		}
		return q
	}
	var summary MarketListingSummary
	if err := build().Select(`COUNT(*) AS total_count,
		COALESCE(SUM(CASE WHEN l.status = 2 THEN 1 ELSE 0 END), 0) AS trading_count,
		COALESCE(SUM(CASE WHEN l.status = 5 THEN 1 ELSE 0 END), 0) AS completed_count,
		COALESCE(SUM(CASE WHEN l.status IN (6,8) THEN 1 ELSE 0 END), 0) AS closed_count,
		COALESCE(SUM(CASE WHEN l.status = 7 THEN 1 ELSE 0 END), 0) AS expired_count`).Scan(&summary).Error; err != nil {
		return nil, 0, summary, err
	}
	var rows []*MarketListing
	if err := build().Select(`l.id, l.tenant_id, l.seller_user_id, l.listing_type, l.status, l.price_fen, l.currency,
		l.allow_barter, l.description, l.expires_at, l.version, l.created_at, l.updated_at`).
		Order("l.created_at DESC, l.id DESC").Offset((filter.Page - 1) * filter.PageSize).Limit(filter.PageSize).
		Scan(&rows).Error; err != nil {
		return nil, 0, summary, err
	}
	ids := make([]int64, 0, len(rows))
	for _, row := range rows {
		ids = append(ids, row.ID)
	}
	items, err := s.loadListingItems(ctx, s.db, ids)
	if err != nil {
		return nil, 0, summary, err
	}
	for _, row := range rows {
		row.Items = items[row.ID]
		if row.Items == nil {
			row.Items = []MarketItem{}
		}
	}
	// attach transaction/offer stats
	if len(ids) > 0 {
		var stats []struct {
			ListingID     int64 `gorm:"column:listing_id"`
			OfferCount    int64 `gorm:"column:offer_count"`
			TransactionID int64 `gorm:"column:transaction_id"`
			BuyerUserID   int64 `gorm:"column:buyer_user_id"`
			DealPriceFen  int64 `gorm:"column:deal_price_fen"`
		}
		if err := s.db.WithContext(ctx).Raw(`SELECT l.id AS listing_id,
			(SELECT COUNT(DISTINCT o.buyer_user_id) FROM trade_market_offer o WHERE o.listing_id=l.id) AS offer_count,
			COALESCE(t.id,0) AS transaction_id, COALESCE(t.buyer_user_id,0) AS buyer_user_id,
			COALESCE(t.cash_fen,0) AS deal_price_fen
			FROM trade_market_listing l
			LEFT JOIN trade_market_transaction t ON t.listing_id=l.id
			WHERE l.id IN ?`, ids).Scan(&stats).Error; err != nil {
			return nil, 0, summary, err
		}
		statMap := make(map[int64]struct {
			OfferCount    int64
			TransactionID int64
			BuyerUserID   int64
			DealPriceFen  int64
		}, len(stats))
		for _, st := range stats {
			statMap[st.ListingID] = struct {
				OfferCount    int64
				TransactionID int64
				BuyerUserID   int64
				DealPriceFen  int64
			}{st.OfferCount, st.TransactionID, st.BuyerUserID, st.DealPriceFen}
		}
		for _, row := range rows {
			if st, ok := statMap[row.ID]; ok {
				row.OfferCount = st.OfferCount
				row.TransactionID = st.TransactionID
				row.BuyerUserID = st.BuyerUserID
				row.DealPriceFen = st.DealPriceFen
			}
		}
		var returns []struct {
			TransactionID int64
			Status        int32
		}
		if err := s.db.WithContext(ctx).Table("trade_market_return").Select("transaction_id, status").
			Where("tenant_id = ? AND transaction_id IN ?", tenant, func() []int64 {
				out := make([]int64, 0, len(rows))
				for _, row := range rows {
					if row.TransactionID > 0 {
						out = append(out, row.TransactionID)
					}
				}
				return out
			}()).Scan(&returns).Error; err == nil {
			retMap := make(map[int64]int32, len(returns))
			for _, r := range returns {
				retMap[r.TransactionID] = r.Status
			}
			for _, row := range rows {
				row.ReturnStatus = retMap[row.TransactionID]
			}
		}
	}
	return rows, summary.TotalCount, summary, nil
}

func (s *Store) AdminGetMarketListing(ctx context.Context, listingID int64) (*MarketListingDetail, error) {
	tenant, err := s.marketTenant(ctx)
	if err != nil {
		return nil, err
	}
	listing, err := s.GetMarketListing(ctx, listingID, 0)
	if err != nil {
		return nil, err
	}
	if listing.TenantID != tenant {
		return nil, ErrNotFound
	}
	offers, err := s.ListMarketOffers(ctx, listingID, 0)
	if err != nil {
		return nil, err
	}
	detail := &MarketListingDetail{Listing: listing, Offers: offers}
	if listing.TransactionID > 0 {
		tr, err := s.loadMarketTransaction(ctx, listing.TransactionID)
		if err != nil && !errors.Is(err, ErrNotFound) {
			return nil, err
		}
		if tr != nil {
			detail.Transaction = tr
			var ret MarketReturn
			res := s.db.WithContext(ctx).Table("trade_market_return").
				Where("tenant_id = ? AND transaction_id = ?", tenant, tr.ID).Limit(1).Find(&ret)
			if res.Error == nil && res.RowsAffected > 0 {
				detail.Return = &ret
				listing.ReturnStatus = ret.Status
			}
		}
	}
	return detail, nil
}
