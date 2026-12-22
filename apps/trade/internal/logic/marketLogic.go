package logic

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	assetsrpc "lucky/apps/assets/assets"
	gacha "lucky/apps/gacha/gacha"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

// ---------- 公共辅助 ----------

type marketBase struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func newMarketBase(ctx context.Context, svcCtx *svc.ServiceContext) marketBase {
	return marketBase{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func mapMarketError(ctx context.Context, err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	logx.WithContext(ctx).Errorf("trade market: %v", err)
	switch {
	case errors.Is(err, store.ErrNotFound):
		return status.Error(codes.NotFound, err.Error())
	case errors.Is(err, store.ErrInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, store.ErrConflict):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, store.ErrUnauthenticated):
		return status.Error(codes.Unauthenticated, "tenant_id missing")
	default:
		return status.Error(codes.Internal, err.Error())
	}
}

func ensureMarketTenant(ctx context.Context, tenant int64) context.Context {
	if _, err := tenantctx.FromContext(ctx); err == nil {
		return ctx
	}
	if tenant > 0 {
		return tenantctx.WithTenant(ctx, tenant)
	}
	return ctx
}

func maskMarketUserName(userID int64) string {
	digits := strconv.FormatInt(userID, 10)
	if len(digits) > 2 {
		digits = digits[len(digits)-2:]
	}
	if digits == "" {
		return "用户***"
	}
	return "用户***" + digits
}

func marketListingTypeText(value int32) string {
	switch value {
	case 1:
		return "一口价"
	case 2:
		return "可议价"
	case 3:
		return "换物"
	case 4:
		return "混合"
	default:
		return "未知类型"
	}
}

func marketListingStatusText(value int32) string {
	switch value {
	case 1:
		return "草稿"
	case 2:
		return "挂售中"
	case 3:
		return "已匹配"
	case 4:
		return "结算中"
	case 5:
		return "已完成"
	case 6:
		return "已取消"
	case 7:
		return "已过期"
	case 8:
		return "已关闭"
	default:
		return "未知状态"
	}
}

func marketAdminListingStatusText(value int32) string {
	switch value {
	case 1:
		return "草稿"
	case 2:
		return "挂售中"
	case 3:
		return "已匹配"
	case 4:
		return "结算中"
	case 5:
		return "已完成"
	case 6, 8:
		return "已关闭"
	case 7:
		return "已过期"
	default:
		return "未知状态"
	}
}

func marketOfferStatusText(value int32) string {
	switch value {
	case 1:
		return "待处理"
	case 2:
		return "已接受"
	case 3:
		return "已拒绝"
	case 4:
		return "已撤回"
	case 5:
		return "已过期"
	case 6:
		return "失败"
	default:
		return "未知状态"
	}
}

func marketTransactionStatusText(value int32) string {
	switch value {
	case 1:
		return "已创建"
	case 2:
		return "资产已预留"
	case 3:
		return "资金已冻结"
	case 4:
		return "结算中"
	case 5:
		return "已完成"
	case 6:
		return "补偿中"
	case 7:
		return "失败"
	default:
		return "未知状态"
	}
}

func marketReturnStatusText(value int32) string {
	switch value {
	case 1:
		return "待卖家处理"
	case 2:
		return "已同意"
	case 3:
		return "已拒绝"
	default:
		return ""
	}
}

func toProtoMarketItem(item store.MarketItem) *trade.MarketItem {
	return &trade.MarketItem{
		AssetId: item.AssetID, SkuId: item.SkuID, Name: item.Name, ImageUrl: item.ImageURL,
		AcquiredAtUnixMillis: item.AcquiredAtUnixMillis, State: item.State, Channel: item.Channel,
	}
}

func toProtoMarketItems(items []store.MarketItem) []*trade.MarketItem {
	out := make([]*trade.MarketItem, 0, len(items))
	for _, item := range items {
		out = append(out, toProtoMarketItem(item))
	}
	return out
}

func toProtoMarketListing(row *store.MarketListing, viewerID int64) *trade.TradeListing {
	if row == nil {
		return nil
	}
	items := toProtoMarketItems(row.Items)
	return &trade.TradeListing{
		Id: row.ID, SellerUserId: row.SellerUserID, SellerName: maskMarketUserName(row.SellerUserID),
		SellerAvatar: "/static/art/avatar.png", Description: row.Description,
		PriceFen: row.PriceFen, Type: row.ListingType, TypeText: marketListingTypeText(row.ListingType),
		AllowBarter: row.AllowBarter, Status: row.Status, StatusText: marketListingStatusText(row.Status),
		OfferCount: uint32(row.OfferCount), CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
		ExpiresAtUnixMillis: row.ExpiresAt.UnixMilli(), Items: items, ItemCount: int32(len(items)),
		IsOwner: viewerID > 0 && viewerID == row.SellerUserID,
	}
}

func toProtoMarketOffer(row *store.MarketOffer) *trade.Offer {
	if row == nil {
		return nil
	}
	assetIDs := make([]int64, 0, len(row.Items))
	for _, item := range row.Items {
		assetIDs = append(assetIDs, item.AssetID)
	}
	return &trade.Offer{
		OfferId: row.ID, ListingId: row.ListingID, BuyerUserId: row.BuyerUserID,
		BuyerName: maskMarketUserName(row.BuyerUserID), CashFen: row.CashFen,
		Status: row.Status, StatusText: marketOfferStatusText(row.Status),
		AssetIds: assetIDs, Items: toProtoMarketItems(row.Items), ItemCount: int32(len(assetIDs)),
		CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
	}
}

func toProtoMarketTransaction(row *store.MarketTransaction) *trade.TradeTransaction {
	if row == nil {
		return nil
	}
	listingIDs := make([]int64, 0, len(row.ListingItems))
	for _, item := range row.ListingItems {
		listingIDs = append(listingIDs, item.AssetID)
	}
	offerIDs := make([]int64, 0, len(row.OfferItems))
	for _, item := range row.OfferItems {
		offerIDs = append(offerIDs, item.AssetID)
	}
	return &trade.TradeTransaction{
		TransactionId: row.ID, ListingId: row.ListingID, OfferId: row.OfferID,
		SellerUserId: row.SellerUserID, BuyerUserId: row.BuyerUserID,
		Status: row.Status, StatusText: marketTransactionStatusText(row.Status),
		CashFen: row.CashFen, Description: row.Description,
		ListingAssetIds: listingIDs, OfferAssetIds: offerIDs,
		ListingItems: toProtoMarketItems(row.ListingItems), OfferItems: toProtoMarketItems(row.OfferItems),
		CreatedAtUnixMillis: row.CreatedAt.UnixMilli(), UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(),
	}
}

func toProtoMarketReturn(row *store.MarketReturn) *trade.TradeReturn {
	if row == nil {
		return nil
	}
	return &trade.TradeReturn{
		ReturnId: row.ID, TransactionId: row.TransactionID, ListingId: row.ListingID,
		SellerUserId: row.SellerUserID, BuyerUserId: row.BuyerUserID,
		Status: row.Status, StatusText: marketReturnStatusText(row.Status),
		Reason: row.Reason, SellerReason: row.SellerReason, CashFen: row.CashFen,
		CreatedAtUnixMillis: row.CreatedAt.UnixMilli(), UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(),
	}
}

func toProtoAdminJishiOrder(row *store.MarketListing) *trade.AdminJishiOrder {
	if row == nil {
		return nil
	}
	imageURLs := make([]string, 0, len(row.Items))
	seen := map[string]bool{}
	for _, item := range row.Items {
		url := strings.TrimSpace(item.ImageURL)
		if url == "" || seen[url] {
			continue
		}
		seen[url] = true
		imageURLs = append(imageURLs, url)
	}
	coverURL := ""
	if len(imageURLs) > 0 {
		coverURL = imageURLs[0]
	}
	endedAt := int64(0)
	if row.Status == store.MarketListingCompleted || row.Status == store.MarketListingCancelled ||
		row.Status == store.MarketListingExpired || row.Status == store.MarketListingAdminClosed {
		endedAt = row.UpdatedAt.UnixMilli()
	}
	buyerName := ""
	if row.BuyerUserID > 0 {
		buyerName = maskMarketUserName(row.BuyerUserID)
	}
	return &trade.AdminJishiOrder{
		Id: row.ID, OrderNo: "JS" + strconv.FormatInt(row.ID, 10),
		CoverUrl: coverURL, ImageUrls: imageURLs,
		SellerUserId: row.SellerUserID, SellerName: maskMarketUserName(row.SellerUserID),
		BuyerUserId: row.BuyerUserID, BuyerName: buyerName,
		ListingType: row.ListingType, ListingTypeText: marketListingTypeText(row.ListingType),
		Status: row.Status, StatusText: marketAdminListingStatusText(row.Status),
		PriceFen: row.PriceFen, DealPriceFen: row.DealPriceFen, Currency: row.Currency,
		AllowBarter: row.AllowBarter, Description: row.Description,
		ItemCount: int32(len(row.Items)), OfferCount: int32(row.OfferCount),
		TransactionId: row.TransactionID, ReturnStatus: row.ReturnStatus,
		ReturnStatusText:    marketReturnStatusText(row.ReturnStatus),
		CreatedAtUnixMillis: row.CreatedAt.UnixMilli(), ExpiresAtUnixMillis: row.ExpiresAt.UnixMilli(),
		EndedAtUnixMillis: endedAt, UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(),
	}
}

func toProtoAdminJishiDetail(detail *store.MarketListingDetail) *trade.AdminJishiOrderDetail {
	if detail == nil || detail.Listing == nil {
		return nil
	}
	out := &trade.AdminJishiOrderDetail{
		Order:         toProtoAdminJishiOrder(detail.Listing),
		ReservationId: "", Version: detail.Listing.Version,
		Items: toProtoMarketItems(detail.Listing.Items),
	}
	for _, offer := range detail.Offers {
		out.Offers = append(out.Offers, toProtoMarketOffer(offer))
	}
	if detail.Transaction != nil {
		out.Transaction = toProtoMarketTransaction(detail.Transaction)
	}
	if detail.Return != nil {
		out.Return = toProtoMarketReturn(detail.Return)
	}
	return out
}

func (m *marketBase) loadOwnedWarehouseItems(userID int64, assetIDs []int64) ([]store.MarketItem, error) {
	if len(assetIDs) == 0 {
		return nil, status.Error(codes.InvalidArgument, "assets required")
	}
	seen := make(map[int64]bool, len(assetIDs))
	items := make([]store.MarketItem, 0, len(assetIDs))
	for _, assetID := range assetIDs {
		if assetID <= 0 || seen[assetID] {
			return nil, status.Error(codes.InvalidArgument, "invalid asset id")
		}
		seen[assetID] = true
		resp, err := m.svcCtx.Gacha.GetWarehouseItem(m.ctx, &gacha.GetWarehouseItemRequest{UserId: userID, ItemId: assetID})
		if err != nil || resp == nil || resp.Item == nil {
			return nil, status.Error(codes.FailedPrecondition, "asset unavailable")
		}
		item := resp.Item
		if item.Status != gacha.WarehouseStatus_WAREHOUSE_STATUS_IN_WAREHOUSE ||
			item.ItemType != gacha.WarehouseItemType_WAREHOUSE_ITEM_TYPE_GOODS {
			return nil, status.Error(codes.FailedPrecondition, "asset unavailable")
		}
		if item.ExpiresAt > 0 && time.Unix(item.ExpiresAt, 0).Before(time.Now()) {
			return nil, status.Error(codes.FailedPrecondition, "asset expired")
		}
		items = append(items, store.MarketItem{
			AssetID: item.Id, SkuID: item.SkuId, Name: item.Name, ImageURL: item.ImageUrl,
			AcquiredAtUnixMillis: item.CreatedAt * 1000, State: 1, Channel: 1,
		})
	}
	return items, nil
}

func itemAssetIDs(items []store.MarketItem) []int64 {
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		ids = append(ids, item.AssetID)
	}
	return ids
}

func (m *marketBase) transferItems(fromUserID, toUserID int64, assetIDs []int64) error {
	if len(assetIDs) == 0 {
		return nil
	}
	_, err := m.svcCtx.Gacha.TransferWarehouseItems(m.ctx, &gacha.TransferWarehouseItemsRequest{
		FromUserId: fromUserID, ToUserId: toUserID, ItemIds: assetIDs,
	})
	return err
}

func (m *marketBase) holdCash(userID, amountFen int64, requestID, bizID string) error {
	if amountFen <= 0 {
		return nil
	}
	_, err := m.svcCtx.Assets.Hold(m.ctx, &assetsrpc.HoldRequest{
		RequestId: requestID, UserId: userID, WalletKind: assetsrpc.WalletKind_WALLET_KIND_CASH,
		AmountFen: amountFen, BizType: "market_trade", BizId: bizID,
	})
	return err
}

func (m *marketBase) captureCash(requestID, paymentID string) error {
	_, err := m.svcCtx.Assets.CaptureHold(m.ctx, &assetsrpc.CaptureHoldRequest{
		RequestId: requestID, PaymentId: paymentID,
	})
	return err
}

func (m *marketBase) creditCash(userID, amountFen int64, requestID, bizID string) error {
	if amountFen <= 0 {
		return nil
	}
	_, err := m.svcCtx.Assets.Credit(m.ctx, &assetsrpc.CreditRequest{
		RequestId: requestID, UserId: userID, WalletKind: assetsrpc.WalletKind_WALLET_KIND_CASH,
		AmountFen: amountFen, BizType: "market_trade", BizId: bizID,
	})
	return err
}

func (m *marketBase) releaseCash(requestID, reason string) {
	if _, err := m.svcCtx.Assets.ReleaseHold(m.ctx, &assetsrpc.ReleaseHoldRequest{
		RequestId: requestID, Reason: reason,
	}); err != nil {
		m.Errorf("market release hold failed request_id=%s: %v", requestID, err)
	}
}

func (m *marketBase) safeTransfer(fromUserID, toUserID int64, assetIDs []int64, label string) {
	if err := m.transferItems(fromUserID, toUserID, assetIDs); err != nil {
		m.Errorf("market compensate transfer %s failed: %v", label, err)
	}
}

// ---------- 配置 ----------

type GetTradeConfigLogic struct{ marketBase }

func NewGetTradeConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTradeConfigLogic {
	return &GetTradeConfigLogic{newMarketBase(ctx, svcCtx)}
}

func (l *GetTradeConfigLogic) GetTradeConfig(in *trade.GetTradeConfigRequest) (*trade.GetTradeConfigResponse, error) {
	if _, err := tenantID(l.ctx); err != nil {
		return nil, err
	}
	cfg, err := l.svcCtx.Store.GetMarketConfig(l.ctx)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.GetTradeConfigResponse{Config: &trade.TradeConfig{
		BidMinBps: cfg.BidMinBps, BidMaxBps: cfg.BidMaxBps,
	}}, nil
}

type SaveTradeConfigLogic struct{ marketBase }

func NewSaveTradeConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveTradeConfigLogic {
	return &SaveTradeConfigLogic{newMarketBase(ctx, svcCtx)}
}

func (l *SaveTradeConfigLogic) SaveTradeConfig(in *trade.SaveTradeConfigRequest) (*trade.SaveTradeConfigResponse, error) {
	cfg, err := l.svcCtx.Store.SaveMarketConfig(l.ctx, in.BidMinBps, in.BidMaxBps)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.SaveTradeConfigResponse{Config: &trade.TradeConfig{
		BidMinBps: cfg.BidMinBps, BidMaxBps: cfg.BidMaxBps,
	}}, nil
}

// ---------- 资产与挂售 ----------

type ListTradeAssetsLogic struct{ marketBase }

func NewListTradeAssetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTradeAssetsLogic {
	return &ListTradeAssetsLogic{newMarketBase(ctx, svcCtx)}
}

func (l *ListTradeAssetsLogic) ListTradeAssets(in *trade.ListTradeAssetsRequest) (*trade.ListTradeAssetsResponse, error) {
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	listed, err := l.svcCtx.Store.ListActiveListingAssetIDs(l.ctx, in.UserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	out := &trade.ListTradeAssetsResponse{Items: []*trade.MarketItem{}}
	token := ""
	for page := 0; page < 10; page++ {
		resp, err := l.svcCtx.Gacha.ListWarehouse(l.ctx, &gacha.ListWarehouseRequest{
			UserId: in.UserId, ItemType: gacha.WarehouseItemType_WAREHOUSE_ITEM_TYPE_GOODS,
			Status:   gacha.WarehouseStatus_WAREHOUSE_STATUS_IN_WAREHOUSE,
			PageSize: 100, PageToken: token,
		})
		if err != nil {
			return nil, err
		}
		for _, item := range resp.Items {
			if item == nil || listed[item.Id] {
				continue
			}
			if item.ExpiresAt > 0 && time.Unix(item.ExpiresAt, 0).Before(time.Now()) {
				continue
			}
			out.Items = append(out.Items, &trade.MarketItem{
				AssetId: item.Id, SkuId: item.SkuId, Name: item.Name, ImageUrl: item.ImageUrl,
				AcquiredAtUnixMillis: item.CreatedAt * 1000, State: 1, Channel: 1,
			})
		}
		if resp.NextPageToken == "" || resp.NextPageToken == token {
			break
		}
		token = resp.NextPageToken
	}
	out.Total = uint64(len(out.Items))
	return out, nil
}

type ListListingsLogic struct{ marketBase }

func NewListListingsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListListingsLogic {
	return &ListListingsLogic{newMarketBase(ctx, svcCtx)}
}

func (l *ListListingsLogic) ListListings(in *trade.ListListingsRequest) (*trade.ListListingsResponse, error) {
	rows, total, err := l.svcCtx.Store.ListMarketListings(l.ctx, in.Scope, in.ViewerUserId, in.Keyword, in.Sort, int(in.Page), int(in.PageSize))
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	out := &trade.ListListingsResponse{Items: make([]*trade.TradeListing, 0, len(rows)), Total: uint64(total)}
	for _, row := range rows {
		out.Items = append(out.Items, toProtoMarketListing(row, in.ViewerUserId))
	}
	return out, nil
}

type GetListingLogic struct{ marketBase }

func NewGetListingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetListingLogic {
	return &GetListingLogic{newMarketBase(ctx, svcCtx)}
}

func (l *GetListingLogic) GetListing(in *trade.GetListingRequest) (*trade.ListingResponse, error) {
	row, err := l.svcCtx.Store.GetMarketListing(l.ctx, in.ListingId, in.ViewerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.ListingResponse{Listing: toProtoMarketListing(row, in.ViewerUserId)}, nil
}

type CreateListingLogic struct{ marketBase }

func NewCreateListingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateListingLogic {
	return &CreateListingLogic{newMarketBase(ctx, svcCtx)}
}

func (l *CreateListingLogic) CreateListing(in *trade.CreateListingRequest) (*trade.ListingResponse, error) {
	if in.SellerUserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "seller required")
	}
	if len([]rune(strings.TrimSpace(in.Description))) > 300 {
		return nil, status.Error(codes.InvalidArgument, "description too long")
	}
	items, err := l.loadOwnedWarehouseItems(in.SellerUserId, in.AssetIds)
	if err != nil {
		return nil, err
	}
	row, err := l.svcCtx.Store.CreateMarketListing(l.ctx, in.SellerUserId, in.Type, in.PriceFen,
		in.AllowBarter, in.Description, items)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.ListingResponse{Listing: toProtoMarketListing(row, in.SellerUserId)}, nil
}

type CancelListingLogic struct{ marketBase }

func NewCancelListingLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CancelListingLogic {
	return &CancelListingLogic{newMarketBase(ctx, svcCtx)}
}

func (l *CancelListingLogic) CancelListing(in *trade.CancelListingRequest) (*trade.ListingResponse, error) {
	if in.ListingId <= 0 || in.SellerUserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "listing_id/seller_user_id required")
	}
	row, err := l.svcCtx.Store.CancelMarketListing(l.ctx, in.ListingId, in.SellerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.ListingResponse{Listing: toProtoMarketListing(row, in.SellerUserId)}, nil
}

// ---------- 报价 ----------

type ListOffersLogic struct{ marketBase }

func NewListOffersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListOffersLogic {
	return &ListOffersLogic{newMarketBase(ctx, svcCtx)}
}

func (l *ListOffersLogic) ListOffers(in *trade.ListOffersRequest) (*trade.ListOffersResponse, error) {
	if in.ListingId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "listing_id required")
	}
	rows, err := l.svcCtx.Store.ListMarketOffers(l.ctx, in.ListingId, in.ViewerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	out := &trade.ListOffersResponse{Items: make([]*trade.Offer, 0, len(rows)), Total: uint64(len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, toProtoMarketOffer(row))
	}
	return out, nil
}

type CreateOfferLogic struct{ marketBase }

func NewCreateOfferLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateOfferLogic {
	return &CreateOfferLogic{newMarketBase(ctx, svcCtx)}
}

func (l *CreateOfferLogic) CreateOffer(in *trade.CreateOfferRequest) (*trade.CreateOfferResponse, error) {
	if in.ListingId <= 0 || in.BuyerUserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "listing_id/buyer_user_id required")
	}
	var items []store.MarketItem
	if len(in.AssetIds) > 0 {
		loaded, err := l.loadOwnedWarehouseItems(in.BuyerUserId, in.AssetIds)
		if err != nil {
			return nil, err
		}
		items = loaded
	}
	offer, err := l.svcCtx.Store.CreateMarketOffer(l.ctx, in.ListingId, in.BuyerUserId, in.CashFen, items)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.CreateOfferResponse{Offer: toProtoMarketOffer(offer)}, nil
}

type AcceptOfferLogic struct{ marketBase }

func NewAcceptOfferLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AcceptOfferLogic {
	return &AcceptOfferLogic{newMarketBase(ctx, svcCtx)}
}

func (l *AcceptOfferLogic) AcceptOffer(in *trade.AcceptOfferRequest) (*trade.TransactionResponse, error) {
	if in.ListingId <= 0 || in.OfferId <= 0 || in.SellerUserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "listing_id/offer_id/seller_user_id required")
	}
	prep, err := l.svcCtx.Store.PrepareAcceptOffer(l.ctx, in.ListingId, in.OfferId, in.SellerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	if prep.Transaction == nil {
		return nil, status.Error(codes.Internal, "transaction missing")
	}
	if prep.Transaction.Status == store.MarketTxCompleted {
		return &trade.TransactionResponse{Transaction: toProtoMarketTransaction(prep.Transaction)}, nil
	}
	if prep.Transaction.Status != store.MarketTxSettling && prep.Transaction.Status != store.MarketTxCreated {
		return nil, status.Error(codes.FailedPrecondition, "offer already processed")
	}
	txRow, err := l.settleOffer(prep)
	if err != nil {
		return nil, err
	}
	return &trade.TransactionResponse{Transaction: toProtoMarketTransaction(txRow)}, nil
}

func (l *marketBase) settleOffer(prep *store.AcceptOfferContext) (*store.MarketTransaction, error) {
	tx := prep.Transaction
	listingIDs := itemAssetIDs(tx.ListingItems)
	offerIDs := itemAssetIDs(tx.OfferItems)
	holdReq := fmt.Sprintf("market-tx-hold-%d", tx.ID)
	holdDone := false
	offerMoved := false
	captured := false
	abort := func() {
		if err := l.svcCtx.Store.AbortAcceptOffer(l.ctx, tx.ID, tx.ListingID, tx.OfferID); err != nil {
			l.Errorf("market abort accept tx=%d failed: %v", tx.ID, err)
		}
	}
	if tx.CashFen > 0 {
		if err := l.holdCash(tx.BuyerUserID, tx.CashFen, holdReq, strconv.FormatInt(tx.ID, 10)); err != nil {
			abort()
			return nil, err
		}
		holdDone = true
	}
	if err := l.transferItems(tx.SellerUserID, tx.BuyerUserID, listingIDs); err != nil {
		if holdDone {
			l.releaseCash(holdReq, "market offer transfer failed")
		}
		abort()
		return nil, err
	}
	if len(offerIDs) > 0 {
		if err := l.transferItems(tx.BuyerUserID, tx.SellerUserID, offerIDs); err != nil {
			l.safeTransfer(tx.BuyerUserID, tx.SellerUserID, listingIDs, "listing")
			if holdDone {
				l.releaseCash(holdReq, "market offer barter transfer failed")
			}
			abort()
			return nil, err
		}
		offerMoved = true
	}
	if tx.CashFen > 0 {
		if err := l.captureCash(holdReq, fmt.Sprintf("market-tx:%d", tx.ID)); err != nil {
			if offerMoved {
				l.safeTransfer(tx.SellerUserID, tx.BuyerUserID, offerIDs, "offer")
			}
			l.safeTransfer(tx.BuyerUserID, tx.SellerUserID, listingIDs, "listing")
			if holdDone {
				l.releaseCash(holdReq, "market offer capture failed")
			}
			abort()
			return nil, err
		}
		captured = true
		if err := l.creditCash(tx.SellerUserID, tx.CashFen, fmt.Sprintf("market-tx-credit-%d", tx.ID), strconv.FormatInt(tx.ID, 10)); err != nil {
			// 退回买家已扣现金
			if refundErr := l.creditCash(tx.BuyerUserID, tx.CashFen, fmt.Sprintf("market-tx-refund-%d", tx.ID), strconv.FormatInt(tx.ID, 10)); refundErr != nil {
				l.Errorf("market refund buyer tx=%d failed: %v", tx.ID, refundErr)
			}
			if offerMoved {
				l.safeTransfer(tx.SellerUserID, tx.BuyerUserID, offerIDs, "offer")
			}
			l.safeTransfer(tx.BuyerUserID, tx.SellerUserID, listingIDs, "listing")
			abort()
			return nil, err
		}
	}
	_ = captured
	out, err := l.svcCtx.Store.CompleteAcceptOffer(l.ctx, tx.ID)
	if err != nil {
		l.Errorf("market complete accept tx=%d failed: %v", tx.ID, err)
		return nil, mapMarketError(l.ctx, err)
	}
	return out, nil
}

// ---------- 成交 ----------

type ListTransactionsLogic struct{ marketBase }

func NewListTransactionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTransactionsLogic {
	return &ListTransactionsLogic{newMarketBase(ctx, svcCtx)}
}

func (l *ListTransactionsLogic) ListTransactions(in *trade.ListTransactionsRequest) (*trade.ListTransactionsResponse, error) {
	rows, err := l.svcCtx.Store.ListMarketTransactions(l.ctx, in.ViewerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	out := &trade.ListTransactionsResponse{Items: make([]*trade.TradeTransaction, 0, len(rows)), Total: uint64(len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, toProtoMarketTransaction(row))
	}
	return out, nil
}

type GetTransactionLogic struct{ marketBase }

func NewGetTransactionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTransactionLogic {
	return &GetTransactionLogic{newMarketBase(ctx, svcCtx)}
}

func (l *GetTransactionLogic) GetTransaction(in *trade.GetTransactionRequest) (*trade.TransactionResponse, error) {
	row, err := l.svcCtx.Store.GetMarketTransaction(l.ctx, in.TransactionId, in.ViewerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.TransactionResponse{Transaction: toProtoMarketTransaction(row)}, nil
}

// ---------- 售后退货 ----------

type ApplyTradeReturnLogic struct{ marketBase }

func NewApplyTradeReturnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyTradeReturnLogic {
	return &ApplyTradeReturnLogic{newMarketBase(ctx, svcCtx)}
}

func (l *ApplyTradeReturnLogic) ApplyTradeReturn(in *trade.ApplyTradeReturnRequest) (*trade.ReturnResponse, error) {
	if in.TransactionId <= 0 || in.BuyerUserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "transaction_id/buyer_user_id required")
	}
	if len([]rune(strings.TrimSpace(in.Reason))) > 200 {
		return nil, status.Error(codes.InvalidArgument, "reason too long")
	}
	row, err := l.svcCtx.Store.ApplyMarketReturn(l.ctx, in.TransactionId, in.BuyerUserId, in.Reason)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.ReturnResponse{Return: toProtoMarketReturn(row)}, nil
}

type ListTradeReturnsLogic struct{ marketBase }

func NewListTradeReturnsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTradeReturnsLogic {
	return &ListTradeReturnsLogic{newMarketBase(ctx, svcCtx)}
}

func (l *ListTradeReturnsLogic) ListTradeReturns(in *trade.ListTradeReturnsRequest) (*trade.ListTradeReturnsResponse, error) {
	rows, err := l.svcCtx.Store.ListMarketReturns(l.ctx, in.ViewerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	out := &trade.ListTradeReturnsResponse{Items: make([]*trade.TradeReturn, 0, len(rows)), Total: uint64(len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, toProtoMarketReturn(row))
	}
	return out, nil
}

type GetTradeReturnLogic struct{ marketBase }

func NewGetTradeReturnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTradeReturnLogic {
	return &GetTradeReturnLogic{newMarketBase(ctx, svcCtx)}
}

func (l *GetTradeReturnLogic) GetTradeReturn(in *trade.GetTradeReturnRequest) (*trade.ReturnResponse, error) {
	row, err := l.svcCtx.Store.GetMarketReturn(l.ctx, in.ReturnId, in.ViewerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.ReturnResponse{Return: toProtoMarketReturn(row)}, nil
}

type ReviewTradeReturnLogic struct{ marketBase }

func NewReviewTradeReturnLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReviewTradeReturnLogic {
	return &ReviewTradeReturnLogic{newMarketBase(ctx, svcCtx)}
}

func (l *ReviewTradeReturnLogic) ReviewTradeReturn(in *trade.ReviewTradeReturnRequest) (*trade.ReturnResponse, error) {
	if in.ReturnId <= 0 || in.SellerUserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "return_id/seller_user_id required")
	}
	if len([]rune(strings.TrimSpace(in.Reason))) > 200 {
		return nil, status.Error(codes.InvalidArgument, "reason too long")
	}
	ret, err := l.svcCtx.Store.GetMarketReturn(l.ctx, in.ReturnId, in.SellerUserId)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	if in.Approve {
		if ret.Status == store.MarketReturnCompleted {
			return &trade.ReturnResponse{Return: toProtoMarketReturn(ret)}, nil
		}
		if ret.Status != store.MarketReturnPending {
			return nil, status.Error(codes.FailedPrecondition, "return already processed")
		}
		txRow, err := l.svcCtx.Store.GetMarketTransaction(l.ctx, ret.TransactionID, in.SellerUserId)
		if err != nil {
			return nil, mapMarketError(l.ctx, err)
		}
		if err := l.reverseForReturn(ret, txRow); err != nil {
			return nil, err
		}
	}
	updated, _, err := l.svcCtx.Store.ReviewMarketReturn(l.ctx, in.ReturnId, in.SellerUserId, in.Approve, in.Reason)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.ReturnResponse{Return: toProtoMarketReturn(updated)}, nil
}

func (l *marketBase) reverseForReturn(ret *store.MarketReturn, tx *store.MarketTransaction) error {
	listingIDs := itemAssetIDs(tx.ListingItems)
	offerIDs := itemAssetIDs(tx.OfferItems)
	holdReq := fmt.Sprintf("market-return-hold-%d", ret.ID)
	holdDone := false
	offerMoved := false
	if tx.CashFen > 0 {
		if err := l.holdCash(tx.SellerUserID, tx.CashFen, holdReq, strconv.FormatInt(ret.ID, 10)); err != nil {
			return err
		}
		holdDone = true
	}
	if err := l.transferItems(tx.BuyerUserID, tx.SellerUserID, listingIDs); err != nil {
		if holdDone {
			l.releaseCash(holdReq, "market return transfer failed")
		}
		return err
	}
	if len(offerIDs) > 0 {
		if err := l.transferItems(tx.SellerUserID, tx.BuyerUserID, offerIDs); err != nil {
			l.safeTransfer(tx.SellerUserID, tx.BuyerUserID, listingIDs, "return listing")
			if holdDone {
				l.releaseCash(holdReq, "market return barter transfer failed")
			}
			return err
		}
		offerMoved = true
	}
	if tx.CashFen > 0 {
		if err := l.captureCash(holdReq, fmt.Sprintf("market-return:%d", ret.ID)); err != nil {
			if offerMoved {
				l.safeTransfer(tx.BuyerUserID, tx.SellerUserID, offerIDs, "return offer")
			}
			l.safeTransfer(tx.SellerUserID, tx.BuyerUserID, listingIDs, "return listing")
			if holdDone {
				l.releaseCash(holdReq, "market return capture failed")
			}
			return err
		}
		if err := l.creditCash(tx.BuyerUserID, tx.CashFen, fmt.Sprintf("market-return-credit-%d", ret.ID), strconv.FormatInt(ret.ID, 10)); err != nil {
			if refundErr := l.creditCash(tx.SellerUserID, tx.CashFen, fmt.Sprintf("market-return-refund-%d", ret.ID), strconv.FormatInt(ret.ID, 10)); refundErr != nil {
				l.Errorf("market return refund seller return=%d failed: %v", ret.ID, refundErr)
			}
			if offerMoved {
				l.safeTransfer(tx.BuyerUserID, tx.SellerUserID, offerIDs, "return offer")
			}
			l.safeTransfer(tx.SellerUserID, tx.BuyerUserID, listingIDs, "return listing")
			return err
		}
	}
	return nil
}

// ---------- 管理后台 ----------

type AdminListJishiOrdersLogic struct{ marketBase }

func NewAdminListJishiOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminListJishiOrdersLogic {
	return &AdminListJishiOrdersLogic{newMarketBase(ctx, svcCtx)}
}

func (l *AdminListJishiOrdersLogic) AdminListJishiOrders(in *trade.AdminListJishiOrdersRequest) (*trade.AdminListJishiOrdersResponse, error) {
	l.ctx = ensureMarketTenant(l.ctx, in.TenantId)
	rows, total, summary, err := l.svcCtx.Store.AdminListMarketListings(l.ctx, store.MarketListingFilter{
		SellerUserID: in.SellerUserId, BuyerUserID: in.BuyerUserId, Status: in.Status,
		ListingType: in.ListingType, ExcludeRobot: in.ExcludeRobot,
		StartDate: in.StartDate, EndDate: in.EndDate, Page: int(in.Page), PageSize: int(in.PageSize),
	})
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	out := &trade.AdminListJishiOrdersResponse{
		Items: make([]*trade.AdminJishiOrder, 0, len(rows)), Total: uint64(total),
		Summary: &trade.AdminJishiOrderSummary{
			TotalCount: uint64(summary.TotalCount), TradingCount: uint64(summary.TradingCount),
			CompletedCount: uint64(summary.CompletedCount), ClosedCount: uint64(summary.ClosedCount),
			ExpiredCount: uint64(summary.ExpiredCount),
		},
	}
	for _, row := range rows {
		out.Items = append(out.Items, toProtoAdminJishiOrder(row))
	}
	return out, nil
}

type AdminGetJishiOrderLogic struct{ marketBase }

func NewAdminGetJishiOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminGetJishiOrderLogic {
	return &AdminGetJishiOrderLogic{newMarketBase(ctx, svcCtx)}
}

func (l *AdminGetJishiOrderLogic) AdminGetJishiOrder(in *trade.AdminGetJishiOrderRequest) (*trade.AdminGetJishiOrderResponse, error) {
	l.ctx = ensureMarketTenant(l.ctx, in.TenantId)
	if in.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	detail, err := l.svcCtx.Store.AdminGetMarketListing(l.ctx, in.Id)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.AdminGetJishiOrderResponse{Detail: toProtoAdminJishiDetail(detail)}, nil
}

type AdminCloseJishiOrderLogic struct{ marketBase }

func NewAdminCloseJishiOrderLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AdminCloseJishiOrderLogic {
	return &AdminCloseJishiOrderLogic{newMarketBase(ctx, svcCtx)}
}

func (l *AdminCloseJishiOrderLogic) AdminCloseJishiOrder(in *trade.AdminCloseJishiOrderRequest) (*trade.AdminGetJishiOrderResponse, error) {
	l.ctx = ensureMarketTenant(l.ctx, in.TenantId)
	if in.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id required")
	}
	detail, err := l.svcCtx.Store.AdminCloseMarketListing(l.ctx, in.Id, in.Reason)
	if err != nil {
		return nil, mapMarketError(l.ctx, err)
	}
	return &trade.AdminGetJishiOrderResponse{Detail: toProtoAdminJishiDetail(detail)}, nil
}
