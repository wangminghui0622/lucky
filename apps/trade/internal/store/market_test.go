package store

import (
	"context"
	"fmt"
	"testing"
	"time"

	"lucky/pkg/utils/tenantctx"
)

func TestMarketListingOfferSettlementAndReturn(t *testing.T) {
	s := testStore(t)
	ctx := tenantctx.WithTenant(context.Background(), 1)
	now := time.Now().UnixNano()
	sellerID := int64(910001)
	buyerID := int64(910002)
	assetID := now
	description := fmt.Sprintf("market-test-%d", now)

	var listingID, offerID, txID, returnID int64
	t.Cleanup(func() {
		if returnID > 0 {
			_ = s.db.Exec(`DELETE FROM trade_market_return WHERE id = ?`, returnID).Error
		}
		if txID > 0 {
			_ = s.db.Exec(`DELETE FROM trade_market_return WHERE transaction_id = ?`, txID).Error
		}
		if offerID > 0 {
			_ = s.db.Exec(`DELETE FROM trade_market_offer_asset WHERE offer_id = ?`, offerID).Error
			_ = s.db.Exec(`DELETE FROM trade_market_offer WHERE id = ?`, offerID).Error
		}
		if listingID > 0 {
			_ = s.db.Exec(`DELETE FROM trade_market_offer_asset WHERE offer_id IN (SELECT id FROM trade_market_offer WHERE listing_id = ?)`, listingID).Error
			_ = s.db.Exec(`DELETE FROM trade_market_offer WHERE listing_id = ?`, listingID).Error
			_ = s.db.Exec(`DELETE FROM trade_market_transaction WHERE listing_id = ?`, listingID).Error
			_ = s.db.Exec(`DELETE FROM trade_market_listing_asset WHERE listing_id = ?`, listingID).Error
			_ = s.db.Exec(`DELETE FROM trade_market_listing WHERE id = ?`, listingID).Error
		}
	})

	items := []MarketItem{{AssetID: assetID, SkuID: 42, Name: "测试赏品", ImageURL: "https://example.com/a.png"}}
	listing, err := s.CreateMarketListing(ctx, sellerID, 1, 1000, false, description, items)
	if err != nil {
		t.Fatalf("create listing: %v", err)
	}
	listingID = listing.ID
	if listing.Status != MarketListingOpen || listing.PriceFen != 1000 || len(listing.Items) != 1 {
		t.Fatalf("unexpected listing: %+v", listing)
	}

	found, total, err := s.ListMarketListings(ctx, "all", 0, description, "latest", 1, 20)
	if err != nil {
		t.Fatalf("list listings: %v", err)
	}
	if total != 1 || len(found) != 1 || found[0].ID != listing.ID || found[0].OfferCount != 0 {
		t.Fatalf("unexpected listed feed total=%d items=%+v", total, found)
	}

	if _, err := s.CreateMarketOffer(ctx, listing.ID, buyerID, 900, nil); err == nil {
		t.Fatalf("fixed price mismatch should fail")
	}
	offer, err := s.CreateMarketOffer(ctx, listing.ID, buyerID, 1000, nil)
	if err != nil {
		t.Fatalf("create offer: %v", err)
	}
	offerID = offer.ID
	if offer.Status != MarketOfferOpen || offer.CashFen != 1000 {
		t.Fatalf("unexpected offer: %+v", offer)
	}
	offers, err := s.ListMarketOffers(ctx, listing.ID, sellerID)
	if err != nil || len(offers) != 1 || offers[0].ID != offer.ID {
		t.Fatalf("list offers: err=%v offers=%+v", err, offers)
	}
	gotListing, err := s.GetMarketListing(ctx, listing.ID, sellerID)
	if err != nil || gotListing.OfferCount != 1 {
		t.Fatalf("listing offer count: err=%v listing=%+v", err, gotListing)
	}

	prep, err := s.PrepareAcceptOffer(ctx, listing.ID, offer.ID, sellerID)
	if err != nil {
		t.Fatalf("prepare accept: %v", err)
	}
	txID = prep.Transaction.ID
	if txID <= 0 {
		t.Fatalf("transaction id not populated: %+v", prep.Transaction)
	}
	if prep.Transaction.Status != MarketTxSettling || len(prep.Transaction.ListingItems) != 1 {
		t.Fatalf("unexpected prepare tx: %+v", prep.Transaction)
	}
	settled, err := s.CompleteAcceptOffer(ctx, txID)
	if err != nil {
		t.Fatalf("complete accept: %v", err)
	}
	if settled.Status != MarketTxCompleted || settled.CashFen != 1000 || settled.BuyerUserID != buyerID {
		t.Fatalf("unexpected settled tx: %+v", settled)
	}
	// 幂等重放
	replay, err := s.PrepareAcceptOffer(ctx, listing.ID, offer.ID, sellerID)
	if err != nil || replay.Transaction.Status != MarketTxCompleted {
		t.Fatalf("replay prepare: err=%v tx=%+v", err, replay)
	}

	adminRows, adminTotal, summary, err := s.AdminListMarketListings(ctx, MarketListingFilter{
		SellerUserID: sellerID, Page: 1, PageSize: 20,
	})
	if err != nil {
		t.Fatalf("admin list: %v", err)
	}
	if adminTotal < 1 || len(adminRows) == 0 || summary.TotalCount < 1 {
		t.Fatalf("unexpected admin list total=%d rows=%d summary=%+v", adminTotal, len(adminRows), summary)
	}
	var target *MarketListing
	for _, row := range adminRows {
		if row.ID == listing.ID {
			target = row
			break
		}
	}
	if target == nil || target.Status != MarketListingCompleted || target.TransactionID != txID || target.BuyerUserID != buyerID {
		t.Fatalf("admin row missing or incomplete: %+v", target)
	}
	detail, err := s.AdminGetMarketListing(ctx, listing.ID)
	if err != nil {
		t.Fatalf("admin detail: %v", err)
	}
	if detail.Listing == nil || len(detail.Listing.Items) != 1 || len(detail.Offers) != 1 || detail.Transaction == nil {
		t.Fatalf("unexpected admin detail: %+v", detail)
	}

	ret, err := s.ApplyMarketReturn(ctx, txID, buyerID, "不想要了")
	if err != nil {
		t.Fatalf("apply return: %v", err)
	}
	returnID = ret.ID
	if ret.Status != MarketReturnPending || ret.CashFen != 1000 {
		t.Fatalf("unexpected return: %+v", ret)
	}
	reviewed, _, err := s.ReviewMarketReturn(ctx, ret.ID, sellerID, false, "不同意")
	if err != nil {
		t.Fatalf("reject return: %v", err)
	}
	if reviewed.Status != MarketReturnRejected || reviewed.SellerReason != "不同意" {
		t.Fatalf("unexpected rejected return: %+v", reviewed)
	}

	// 后台关闭挂售
	listing2, err := s.CreateMarketListing(ctx, sellerID, 2, 500, false, description+"-2", []MarketItem{{
		AssetID: assetID + 1, SkuID: 43, Name: "测试赏品2",
	}})
	if err != nil {
		t.Fatalf("create second listing: %v", err)
	}
	t.Cleanup(func() {
		_ = s.db.Exec(`DELETE FROM trade_market_listing_asset WHERE listing_id = ?`, listing2.ID).Error
		_ = s.db.Exec(`DELETE FROM trade_market_listing WHERE id = ?`, listing2.ID).Error
	})
	closed, err := s.AdminCloseMarketListing(ctx, listing2.ID, "后台关闭")
	if err != nil {
		t.Fatalf("admin close: %v", err)
	}
	if closed.Listing.Status != MarketListingAdminClosed {
		t.Fatalf("unexpected closed listing: %+v", closed.Listing)
	}
}
