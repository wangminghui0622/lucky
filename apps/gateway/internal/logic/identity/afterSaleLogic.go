package identity

import (
	"context"
	"strconv"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AfterSaleLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAfterSaleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AfterSaleLogic {
	return &AfterSaleLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func afterSaleRequestStatusText(value int32) string {
	switch value {
	case 1:
		return "待审核"
	case 2:
		return "已通过"
	case 3:
		return "退款成功"
	case 4:
		return "已拒绝"
	case 5:
		return "退款异常"
	case 6:
		return "人工处理中"
	default:
		return "待审核"
	}
}

func afterSaleRequestFromProto(item *ops.UserAfterSaleRequest) *types.AfterSaleRequest {
	if item == nil {
		return nil
	}
	source := item.Source
	if source == "" {
		source = "user"
	}
	return &types.AfterSaleRequest{
		RequestId: strconv.FormatUint(item.Id, 10), OrderNo: item.OrderNo,
		AmountFen: item.AmountFen, Status: item.Status,
		StatusText: afterSaleRequestStatusText(item.Status), Source: source,
		ApplyReason: item.ApplyReason, AutoApproved: item.AutoApproved,
		AutoApproveAtUnixMillis: item.AutoApproveAtUnixMillis,
		AuditRemark: item.AuditRemark, ErrorMessage: item.ErrorMessage,
		CreatedAt: item.CreatedAtUnixMillis, UpdatedAt: item.UpdatedAtUnixMillis,
	}
}

func (l *AfterSaleLogic) Overview() (*types.AfterSaleOverviewResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil || tenant <= 0 {
		return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	reply, err := l.svcCtx.OpsRpc.GetUserAfterSales(l.ctx, &ops.GetUserAfterSalesRequest{
		TenantId: uint64(tenant), UserId: uint64(userID),
	})
	if err != nil {
		return nil, err
	}
	out := &types.AfterSaleOverviewResp{
		Orders:   make([]types.AfterSaleOrder, 0, len(reply.Orders)),
		Requests: make([]types.AfterSaleRequest, 0, len(reply.Requests)),
	}
	if limits := reply.Limits; limits != nil {
		out.Limits = types.AfterSaleLimits{
			RefundLimitFen: limits.RefundLimitFen, RefundLimitCount: limits.RefundLimitCount,
			EffectiveLimitFen: limits.EffectiveLimitFen, EffectiveLimitCount: limits.EffectiveLimitCount,
			UsedAmountFen: limits.UsedAmountFen, UsedCount: limits.UsedCount,
			RemainingAmountFen: limits.RemainingAmountFen, RemainingCount: limits.RemainingCount,
		}
	}
	requestByOrder := map[string]*types.AfterSaleRequest{}
	for _, item := range reply.Requests {
		req := afterSaleRequestFromProto(item)
		if req == nil {
			continue
		}
		out.Requests = append(out.Requests, *req)
		if _, exists := requestByOrder[req.OrderNo]; !exists {
			copyReq := *req
			requestByOrder[req.OrderNo] = &copyReq
		}
	}
	for _, item := range reply.Orders {
		if item == nil {
			continue
		}
		order := types.AfterSaleOrder{
			OrderNo: item.OrderNo, AmountFen: item.AmountFen, Currency: "CNY",
			Status: item.Status, StatusText: "已支付",
			PaidAtUnixMillis: item.PaidAtUnixMillis, CreatedAtUnixMillis: item.CreatedAtUnixMillis,
		}
		if req, ok := requestByOrder[item.OrderNo]; ok {
			order.Request = req
			order.CanApply = false
		} else {
			order.CanApply = true
		}
		out.Orders = append(out.Orders, order)
	}
	return out, nil
}

func (l *AfterSaleLogic) Create(req *types.CreateAfterSaleReq) (*types.AfterSaleRequest, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil || tenant <= 0 {
		return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	reply, err := l.svcCtx.OpsRpc.CreateUserAfterSale(l.ctx, &ops.CreateUserAfterSaleRequest{
		TenantId: uint64(tenant), UserId: uint64(userID), OrderNo: req.OrderNo, Reason: req.Reason,
	})
	if err != nil {
		return nil, err
	}
	return afterSaleRequestFromProto(reply.Request), nil
}
