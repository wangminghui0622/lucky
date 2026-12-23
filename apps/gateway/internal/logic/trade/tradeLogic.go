package trade

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	tradepb "lucky/apps/trade/trade"
	"lucky/pkg/utils/tenantctx"
	"lucky/pkg/utils/userctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TradeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTradeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TradeLogic {
	return &TradeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func currentUser(ctx context.Context) (int64, error) {
	userID, ok := userctx.FromContext(ctx)
	if !ok || userID <= 0 {
		return 0, status.Error(codes.Unauthenticated, "unauthorized")
	}
	if _, err := tenantctx.FromContext(ctx); err != nil {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return userID, nil
}

func optionalUser(ctx context.Context) int64 {
	if userID, ok := userctx.FromContext(ctx); ok && userID > 0 {
		return userID
	}
	return 0
}

func parseID(raw string) (int64, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || id <= 0 {
		return 0, status.Error(codes.InvalidArgument, "invalid id")
	}
	return id, nil
}

func parseAssetIDs(raw []string) ([]int64, error) {
	ids := make([]int64, 0, len(raw))
	seen := map[int64]bool{}
	for _, value := range raw {
		id, err := parseID(value)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid asset id")
		}
		if seen[id] {
			return nil, status.Error(codes.InvalidArgument, "duplicated asset id")
		}
		seen[id] = true
		ids = append(ids, id)
	}
	return ids, nil
}

func toTradeItems(items []*tradepb.MarketItem) []types.TradeItem {
	out := make([]types.TradeItem, 0, len(items))
	for _, item := range items {
		if item == nil {
			continue
		}
		out = append(out, types.TradeItem{
			AssetId: strconv.FormatInt(item.AssetId, 10), SkuId: strconv.FormatInt(item.SkuId, 10),
			Name: item.Name, ImageUrl: item.ImageUrl, AcquiredAt: item.AcquiredAtUnixMillis / 1000,
		})
	}
	return out
}

func toTradeListing(item *tradepb.TradeListing) types.TradeListing {
	if item == nil {
		return types.TradeListing{}
	}
	items := toTradeItems(item.Items)
	return types.TradeListing{
		Id: strconv.FormatInt(item.Id, 10), SellerUserId: strconv.FormatInt(item.SellerUserId, 10),
		SellerName: item.SellerName, SellerAvatar: item.SellerAvatar, Description: item.Description,
		PriceFen: item.PriceFen, Type: item.Type, TypeText: item.TypeText, AllowBarter: item.AllowBarter,
		Status: item.Status, StatusText: item.StatusText, OfferCount: int64(item.OfferCount),
		CreatedAt: item.CreatedAtUnixMillis / 1000, ExpiresAt: item.ExpiresAtUnixMillis / 1000,
		Items: items, ItemCount: int32(len(items)), IsOwner: item.IsOwner,
	}
}

func toTradeOffer(item *tradepb.Offer) types.TradeOffer {
	if item == nil {
		return types.TradeOffer{}
	}
	assetIDs := make([]string, 0, len(item.AssetIds))
	for _, id := range item.AssetIds {
		assetIDs = append(assetIDs, strconv.FormatInt(id, 10))
	}
	items := toTradeItems(item.Items)
	return types.TradeOffer{
		OfferId: strconv.FormatInt(item.OfferId, 10), ListingId: strconv.FormatInt(item.ListingId, 10),
		BuyerUserId: strconv.FormatInt(item.BuyerUserId, 10), BuyerName: item.BuyerName,
		CashFen: item.CashFen, Status: item.Status, StatusText: item.StatusText,
		AssetIds: assetIDs, Items: items, ItemCount: int32(len(items)),
		CreatedAt: item.CreatedAtUnixMillis / 1000,
	}
}

func toTradeTransaction(item *tradepb.TradeTransaction) types.TradeTransaction {
	if item == nil {
		return types.TradeTransaction{}
	}
	listingAssetIDs := make([]string, 0, len(item.ListingAssetIds))
	for _, id := range item.ListingAssetIds {
		listingAssetIDs = append(listingAssetIDs, strconv.FormatInt(id, 10))
	}
	offerAssetIDs := make([]string, 0, len(item.OfferAssetIds))
	for _, id := range item.OfferAssetIds {
		offerAssetIDs = append(offerAssetIDs, strconv.FormatInt(id, 10))
	}
	return types.TradeTransaction{
		TransactionId: strconv.FormatInt(item.TransactionId, 10), ListingId: strconv.FormatInt(item.ListingId, 10),
		OfferId: strconv.FormatInt(item.OfferId, 10), SellerUserId: strconv.FormatInt(item.SellerUserId, 10),
		BuyerUserId: strconv.FormatInt(item.BuyerUserId, 10), Status: item.Status, StatusText: item.StatusText,
		CashFen: item.CashFen, Description: item.Description,
		ListingAssetIds: listingAssetIDs, OfferAssetIds: offerAssetIDs,
		ListingItems: toTradeItems(item.ListingItems), OfferItems: toTradeItems(item.OfferItems),
		CreatedAt: item.CreatedAtUnixMillis / 1000, UpdatedAt: item.UpdatedAtUnixMillis / 1000,
	}
}

func toTradeReturn(item *tradepb.TradeReturn) types.TradeReturn {
	if item == nil {
		return types.TradeReturn{}
	}
	return types.TradeReturn{
		ReturnId: strconv.FormatInt(item.ReturnId, 10), TransactionId: strconv.FormatInt(item.TransactionId, 10),
		ListingId: strconv.FormatInt(item.ListingId, 10), SellerUserId: strconv.FormatInt(item.SellerUserId, 10),
		BuyerUserId: strconv.FormatInt(item.BuyerUserId, 10), Status: item.Status, StatusText: item.StatusText,
		Reason: item.Reason, SellerReason: item.SellerReason, CashFen: item.CashFen,
		CreatedAt: item.CreatedAtUnixMillis / 1000, UpdatedAt: item.UpdatedAtUnixMillis / 1000,
	}
}

func (l *TradeLogic) Config() (*types.TradeConfigResp, error) {
	reply, err := l.svcCtx.TradeRpc.GetTradeConfig(l.ctx, &tradepb.GetTradeConfigRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.TradeConfigResp{}
	if reply.Config != nil {
		out.BidMinBps = reply.Config.BidMinBps
		out.BidMaxBps = reply.Config.BidMaxBps
	}
	return out, nil
}

func (l *TradeLogic) Assets() (*types.TradeAssetListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.ListTradeAssets(l.ctx, &tradepb.ListTradeAssetsRequest{UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.TradeAssetListResp{Items: make([]types.TradeAssetItem, 0, len(reply.Items)), Total: int64(reply.Total)}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, types.TradeAssetItem{
			AssetId: strconv.FormatInt(item.AssetId, 10), SkuId: strconv.FormatInt(item.SkuId, 10),
			Name: item.Name, ImageUrl: item.ImageUrl, AcquiredAt: item.AcquiredAtUnixMillis / 1000,
			State: item.State, Channel: item.Channel,
		})
	}
	return out, nil
}

func (l *TradeLogic) ListListings(req *types.TradeListingListReq) (*types.TradeListingListResp, error) {
	viewerID := optionalUser(l.ctx)
	scope := strings.ToLower(strings.TrimSpace(req.Scope))
	if scope == "mine" || scope == "participated" {
		if viewerID <= 0 {
			return nil, status.Error(codes.Unauthenticated, "user session required")
		}
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	reply, err := l.svcCtx.TradeRpc.ListListings(l.ctx, &tradepb.ListListingsRequest{
		Scope: scope, ViewerUserId: viewerID, Keyword: strings.TrimSpace(req.Keyword),
		Sort: strings.TrimSpace(req.Sort), Page: int32(page), PageSize: int32(pageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.TradeListingListResp{Items: make([]types.TradeListing, 0, len(reply.Items)), Total: int64(reply.Total)}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, toTradeListing(item))
	}
	return out, nil
}

func (l *TradeLogic) GetListing(req *types.TradeListingIdReq) (*types.TradeListing, error) {
	id, err := parseID(req.Id)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.GetListing(l.ctx, &tradepb.GetListingRequest{
		ListingId: id, ViewerUserId: optionalUser(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := toTradeListing(reply.Listing)
	return &out, nil
}

func (l *TradeLogic) CreateListing(req *types.TradeListingCreateReq) (*types.TradeListing, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	assetIDs, err := parseAssetIDs(req.AssetIds)
	if err != nil {
		return nil, err
	}
	listingType := req.Type
	if listingType == 0 {
		listingType = 1
	}
	reply, err := l.svcCtx.TradeRpc.CreateListing(l.ctx, &tradepb.CreateListingRequest{
		SellerUserId: userID, AssetIds: assetIDs, Type: listingType,
		PriceFen: req.PriceFen, AllowBarter: req.AllowBarter, Description: req.Description,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	out := toTradeListing(reply.Listing)
	return &out, nil
}

func (l *TradeLogic) CancelListing(req *types.TradeListingIdReq) (*types.TradeListing, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.Id)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.CancelListing(l.ctx, &tradepb.CancelListingRequest{ListingId: id, SellerUserId: userID})
	if err != nil {
		return nil, err
	}
	out := toTradeListing(reply.Listing)
	return &out, nil
}

func (l *TradeLogic) ListOffers(req *types.TradeListingIdReq) (*types.TradeOfferListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.Id)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.ListOffers(l.ctx, &tradepb.ListOffersRequest{ListingId: id, ViewerUserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.TradeOfferListResp{Items: make([]types.TradeOffer, 0, len(reply.Items)), Total: int64(reply.Total)}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, toTradeOffer(item))
	}
	return out, nil
}

func (l *TradeLogic) CreateOffer(req *types.TradeOfferCreateReq) (*types.TradeOfferCreateResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	listingID, err := parseID(req.ListingId)
	if err != nil {
		return nil, err
	}
	assetIDs, err := parseAssetIDs(req.AssetIds)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.CreateOffer(l.ctx, &tradepb.CreateOfferRequest{
		ListingId: listingID, BuyerUserId: userID, CashFen: req.AmountFen,
		AssetIds: assetIDs, IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	offer := reply.Offer
	out := &types.TradeOfferCreateResp{}
	if offer != nil {
		out.OfferId = strconv.FormatInt(offer.OfferId, 10)
		out.ListingId = strconv.FormatInt(offer.ListingId, 10)
		out.Status = offer.Status
		out.CashFen = offer.CashFen
		out.AssetIds = make([]string, 0, len(offer.AssetIds))
		for _, id := range offer.AssetIds {
			out.AssetIds = append(out.AssetIds, strconv.FormatInt(id, 10))
		}
		out.ItemCount = offer.ItemCount
	}
	return out, nil
}

func (l *TradeLogic) AcceptOffer(req *types.TradeOfferAcceptReq) (*types.TradeTransaction, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	listingID, err := parseID(req.ListingId)
	if err != nil {
		return nil, err
	}
	offerID, err := parseID(req.OfferId)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.AcceptOffer(l.ctx, &tradepb.AcceptOfferRequest{
		ListingId: listingID, OfferId: offerID, SellerUserId: userID, IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	out := toTradeTransaction(reply.Transaction)
	return &out, nil
}

func (l *TradeLogic) ListTransactions() (*types.TradeTransactionListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.ListTransactions(l.ctx, &tradepb.ListTransactionsRequest{ViewerUserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.TradeTransactionListResp{Items: make([]types.TradeTransaction, 0, len(reply.Items)), Total: int64(reply.Total)}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, toTradeTransaction(item))
	}
	return out, nil
}

func (l *TradeLogic) GetTransaction(req *types.TradeTransactionIdReq) (*types.TradeTransaction, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.Id)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.GetTransaction(l.ctx, &tradepb.GetTransactionRequest{
		TransactionId: id, ViewerUserId: userID,
	})
	if err != nil {
		return nil, err
	}
	out := toTradeTransaction(reply.Transaction)
	return &out, nil
}

func (l *TradeLogic) ApplyReturn(req *types.TradeReturnApplyReq) (*types.TradeReturn, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.TransactionId)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.ApplyTradeReturn(l.ctx, &tradepb.ApplyTradeReturnRequest{
		TransactionId: id, BuyerUserId: userID, Reason: req.Reason, IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	out := toTradeReturn(reply.Return)
	return &out, nil
}

func (l *TradeLogic) ListReturns() (*types.TradeReturnListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.ListTradeReturns(l.ctx, &tradepb.ListTradeReturnsRequest{ViewerUserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.TradeReturnListResp{Items: make([]types.TradeReturn, 0, len(reply.Items)), Total: int64(reply.Total)}
	for _, item := range reply.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, toTradeReturn(item))
	}
	return out, nil
}

func (l *TradeLogic) GetReturn(req *types.TradeReturnIdReq) (*types.TradeReturn, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.Id)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.GetTradeReturn(l.ctx, &tradepb.GetTradeReturnRequest{ReturnId: id, ViewerUserId: userID})
	if err != nil {
		return nil, err
	}
	out := toTradeReturn(reply.Return)
	return &out, nil
}

func (l *TradeLogic) ReviewReturn(req *types.TradeReturnReviewReq) (*types.TradeReturn, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	id, err := parseID(req.ReturnId)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TradeRpc.ReviewTradeReturn(l.ctx, &tradepb.ReviewTradeReturnRequest{
		ReturnId: id, SellerUserId: userID, Approve: req.Approve, Reason: req.Reason,
		IdempotencyKey: req.IdempotencyKey,
	})
	if err != nil {
		return nil, err
	}
	out := toTradeReturn(reply.Return)
	return &out, nil
}
