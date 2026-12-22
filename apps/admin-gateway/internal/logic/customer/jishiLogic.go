package customer

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	tradepb "lucky/apps/trade/trade"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type JishiLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewJishiLogic(ctx context.Context, svcCtx *svc.ServiceContext) *JishiLogic {
	return &JishiLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func parseJishiUserID(raw string) int64 {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value < 0 {
		return 0
	}
	return value
}

func parseQueryBool(raw string) bool {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "on", "yes":
		return true
	default:
		return false
	}
}

func toJishiOrderItem(item *tradepb.AdminJishiOrder) types.JishiOrderItemResp {
	if item == nil {
		return types.JishiOrderItemResp{}
	}
	imageURLs := item.ImageUrls
	if imageURLs == nil {
		imageURLs = []string{}
	}
	return types.JishiOrderItemResp{
		Id: strconv.FormatInt(item.Id, 10), OrderNo: item.OrderNo,
		CoverUrl: item.CoverUrl, ImageUrls: imageURLs,
		SellerUserId: strconv.FormatInt(item.SellerUserId, 10), SellerName: item.SellerName,
		BuyerUserId: strconv.FormatInt(item.BuyerUserId, 10), BuyerName: item.BuyerName,
		ListingType: item.ListingType, ListingTypeText: item.ListingTypeText,
		Status: item.Status, StatusText: item.StatusText,
		PriceFen: item.PriceFen, DealPriceFen: item.DealPriceFen, Currency: item.Currency,
		AllowBarter: item.AllowBarter, Description: item.Description,
		ItemCount: item.ItemCount, OfferCount: item.OfferCount,
		TransactionId: strconv.FormatInt(item.TransactionId, 10),
		ReturnStatus:  item.ReturnStatus, ReturnStatusText: item.ReturnStatusText,
		CreatedAtUnixMillis: item.CreatedAtUnixMillis, ExpiresAtUnixMillis: item.ExpiresAtUnixMillis,
		EndedAtUnixMillis: item.EndedAtUnixMillis, UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
	}
}

func toJishiOrderDetail(detail *tradepb.AdminJishiOrderDetail) *types.JishiOrderDetailResp {
	if detail == nil {
		return &types.JishiOrderDetailResp{}
	}
	out := &types.JishiOrderDetailResp{
		JishiOrderItemResp: toJishiOrderItem(detail.Order),
		ReservationId:      detail.ReservationId,
		Version:            strconv.FormatInt(detail.Version, 10),
		Items:              make([]types.JishiOrderAssetItem, 0, len(detail.Items)),
		Offers:             make([]types.JishiOfferItem, 0, len(detail.Offers)),
	}
	for _, item := range detail.Items {
		if item == nil {
			continue
		}
		out.Items = append(out.Items, types.JishiOrderAssetItem{
			AssetId: strconv.FormatInt(item.AssetId, 10), SkuId: strconv.FormatInt(item.SkuId, 10),
			Name: item.Name, ImageUrl: item.ImageUrl,
		})
	}
	for _, offer := range detail.Offers {
		if offer == nil {
			continue
		}
		out.Offers = append(out.Offers, types.JishiOfferItem{
			Id:          strconv.FormatInt(offer.OfferId, 10),
			BuyerUserId: strconv.FormatInt(offer.BuyerUserId, 10), BuyerName: offer.BuyerName,
			Status: offer.Status, StatusText: offer.StatusText, CashFen: offer.CashFen,
			Currency: "CNY", ItemCount: offer.ItemCount, CreatedAtUnixMillis: offer.CreatedAtUnixMillis,
			UpdatedAtUnixMillis: offer.CreatedAtUnixMillis,
		})
	}
	if tx := detail.Transaction; tx != nil {
		out.Transaction = &types.JishiTransactionDetail{
			Id: strconv.FormatInt(tx.TransactionId, 10), OfferId: strconv.FormatInt(tx.OfferId, 10),
			SellerUserId: strconv.FormatInt(tx.SellerUserId, 10), BuyerUserId: strconv.FormatInt(tx.BuyerUserId, 10),
			Status: tx.Status, StatusText: tx.StatusText, CashFen: tx.CashFen, Currency: "CNY",
			CreatedAtUnixMillis: tx.CreatedAtUnixMillis, UpdatedAtUnixMillis: tx.UpdatedAtUnixMillis,
		}
	}
	if ret := detail.Return; ret != nil {
		out.Return = &types.JishiReturnDetail{
			Id: strconv.FormatInt(ret.ReturnId, 10), TransactionId: strconv.FormatInt(ret.TransactionId, 10),
			Status: ret.Status, StatusText: ret.StatusText, Reason: ret.Reason, SellerReason: ret.SellerReason,
			CashFen: ret.CashFen, Currency: "CNY",
			CreatedAtUnixMillis: ret.CreatedAtUnixMillis, UpdatedAtUnixMillis: ret.UpdatedAtUnixMillis,
		}
	}
	return out
}

func (l *JishiLogic) List(req *types.JishiOrderListReq) (*types.JishiOrderListResp, error) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 15
	}
	reply, err := l.svcCtx.TradeRpc.AdminListJishiOrders(l.ctx, &tradepb.AdminListJishiOrdersRequest{
		TenantId: int64(customerTenant(l.ctx)), SellerUserId: parseJishiUserID(req.SellerUserId),
		BuyerUserId: parseJishiUserID(req.BuyerUserId), Status: req.Status, ListingType: req.ListingType,
		ExcludeRobot: parseQueryBool(req.ExcludeRobot), StartDate: req.StartDate, EndDate: req.EndDate,
		Page: int32(page), PageSize: int32(pageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.JishiOrderListResp{
		Items: make([]types.JishiOrderItemResp, 0, len(reply.Items)),
		Total: strconv.FormatUint(reply.Total, 10),
	}
	if reply.Summary != nil {
		out.Summary = types.JishiOrderSummaryResp{
			TotalCount: int64(reply.Summary.TotalCount), TradingCount: int64(reply.Summary.TradingCount),
			CompletedCount: int64(reply.Summary.CompletedCount), ClosedCount: int64(reply.Summary.ClosedCount),
			ExpiredCount: int64(reply.Summary.ExpiredCount),
		}
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, toJishiOrderItem(item))
	}
	return out, nil
}

func (l *JishiLogic) Get(req *types.JishiOrderIdReq) (*types.JishiOrderDetailResp, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(req.Id), 10, 64)
	if err != nil || id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	reply, err := l.svcCtx.TradeRpc.AdminGetJishiOrder(l.ctx, &tradepb.AdminGetJishiOrderRequest{
		TenantId: int64(customerTenant(l.ctx)), Id: id,
	})
	if err != nil {
		return nil, err
	}
	return toJishiOrderDetail(reply.Detail), nil
}

func (l *JishiLogic) Close(req *types.JishiCloseOrderReq) (*types.JishiOrderDetailResp, error) {
	id, err := strconv.ParseInt(strings.TrimSpace(req.Id), 10, 64)
	if err != nil || id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid order id")
	}
	reply, err := l.svcCtx.TradeRpc.AdminCloseJishiOrder(l.ctx, &tradepb.AdminCloseJishiOrderRequest{
		TenantId: int64(customerTenant(l.ctx)), Id: id, Reason: req.Reason,
	})
	if err != nil {
		return nil, err
	}
	return toJishiOrderDetail(reply.Detail), nil
}

func (l *JishiLogic) GetConfig() (*types.JishiConfigResp, error) {
	reply, err := l.svcCtx.TradeRpc.GetTradeConfig(l.ctx, &tradepb.GetTradeConfigRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.JishiConfigResp{}
	if reply.Config != nil {
		out.Config = types.JishiConfigItem{
			BidMinBps: reply.Config.BidMinBps, BidMaxBps: reply.Config.BidMaxBps,
		}
	}
	return out, nil
}

func (l *JishiLogic) SaveConfig(req *types.SaveJishiConfigReq) (*types.JishiConfigResp, error) {
	reply, err := l.svcCtx.TradeRpc.SaveTradeConfig(l.ctx, &tradepb.SaveTradeConfigRequest{
		BidMinBps: req.Config.BidMinBps, BidMaxBps: req.Config.BidMaxBps,
	})
	if err != nil {
		return nil, err
	}
	out := &types.JishiConfigResp{}
	if reply.Config != nil {
		out.Config = types.JishiConfigItem{
			BidMinBps: reply.Config.BidMinBps, BidMaxBps: reply.Config.BidMaxBps,
		}
	}
	return out, nil
}
