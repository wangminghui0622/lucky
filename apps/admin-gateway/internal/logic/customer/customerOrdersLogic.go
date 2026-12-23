package customer

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type CustomerOrdersLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCustomerOrdersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CustomerOrdersLogic {
	return &CustomerOrdersLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func customerTenant(ctx context.Context) uint64 {
	if value, err := tenantctx.FromContext(ctx); err == nil && value > 0 {
		return uint64(value)
	}
	return 1
}

func millisString(value int64) string {
	if value <= 0 {
		return ""
	}
	return strconv.FormatInt(value, 10)
}

func rechargeStatusName(value int32) string {
	names := []string{"", "RECHARGE_ORDER_STATUS_INIT", "RECHARGE_ORDER_STATUS_EXCEPTION", "RECHARGE_ORDER_STATUS_CANCELED",
		"RECHARGE_ORDER_STATUS_COMPLETED", "RECHARGE_ORDER_STATUS_CLOSED", "RECHARGE_ORDER_STATUS_FAILED",
		"RECHARGE_ORDER_STATUS_REFUNDING", "RECHARGE_ORDER_STATUS_REFUND_EXCEPTION", "RECHARGE_ORDER_STATUS_REFUNDED",
		"RECHARGE_ORDER_STATUS_REFUND_FAILED", "RECHARGE_ORDER_STATUS_FORCE_REFUNDING",
		"RECHARGE_ORDER_STATUS_FORCE_REFUND_EXCEPTION", "RECHARGE_ORDER_STATUS_FORCE_REFUNDED",
		"RECHARGE_ORDER_STATUS_FORCE_REFUND_FAILED"}
	if int(value) >= 0 && int(value) < len(names) {
		return names[value]
	}
	return ""
}

func refundStatusName(value int32) string {
	names := []string{"", "REFUND_ORDER_STATUS_PENDING", "REFUND_ORDER_STATUS_APPROVED",
		"REFUND_ORDER_STATUS_SUCCESS", "REFUND_ORDER_STATUS_REJECTED", "REFUND_ORDER_STATUS_EXCEPTION",
		"REFUND_ORDER_STATUS_MANUAL"}
	if int(value) >= 0 && int(value) < len(names) {
		return names[value]
	}
	return ""
}

func shipmentStatusName(value int32) string {
	names := []string{"", "SHIPMENT_ORDER_STATUS_PENDING_PAYMENT", "SHIPMENT_ORDER_STATUS_PENDING_FINAL",
		"SHIPMENT_ORDER_STATUS_PENDING_SHIPMENT", "SHIPMENT_ORDER_STATUS_PENDING_RECEIPT",
		"SHIPMENT_ORDER_STATUS_COMPLETED", "SHIPMENT_ORDER_STATUS_CLOSED", "SHIPMENT_ORDER_STATUS_USER_CLOSED",
		"SHIPMENT_ORDER_STATUS_PREPARING"}
	if int(value) >= 0 && int(value) < len(names) {
		return names[value]
	}
	return ""
}

func (l *CustomerOrdersLogic) ListRecharge(req *types.ListRechargeOrdersReq) (*types.ListRechargeOrdersResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListRechargeOrders(l.ctx, &ops.ListRechargeOrdersRequest{
		TenantId: customerTenant(l.ctx), Keyword: req.Keyword, Status: req.Status,
		RechargeType: req.RechargeType, Platform: req.Platform, PayKeyword: req.PayKeyword,
		MinAmountFen: req.MinAmountFen, MaxAmountFen: req.MaxAmountFen, TimeField: req.TimeField,
		StartAtUnixMillis: req.StartAtUnixMillis, EndAtUnixMillis: req.EndAtUnixMillis,
		Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListRechargeOrdersResp{Items: make([]types.RechargeOrderResp, 0, len(reply.Items)), Total: strconv.FormatUint(reply.Total, 10)}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.RechargeOrderResp{
			DbId: strconv.FormatUint(item.Id, 10), OrderNo: item.OrderNo, UserId: strconv.FormatUint(item.UserId, 10),
			UserNickname: item.Nickname, AmountFen: item.AmountFen, CreditedFen: item.CreditedFen,
			DiscountFen: item.DiscountFen, Platform: item.Platform, Status: rechargeStatusName(item.Status),
			RechargeType: item.RechargeType, CreatedAtUnixMillis: millisString(item.CreatedAtUnixMillis),
			CompletedAtUnixMillis: millisString(item.CompletedAtUnixMillis), RefundedAtUnixMillis: millisString(item.RefundedAtUnixMillis),
			RefundAmountFen: item.RefundAmountFen, RefundOrderNo: item.RefundOrderNo,
			PayPlatformOrderId: item.PayPlatformOrderId, PayPlatformOpenid: item.PayPlatformOpenid, ErrorMessage: item.ErrorMessage,
		})
	}
	return out, nil
}

func (l *CustomerOrdersLogic) RefundRecharge(req *types.RefundRechargeOrdersReq) (*types.RefundRechargeOrdersResp, error) {
	ids := make([]uint64, 0, len(req.Ids))
	for _, value := range req.Ids {
		if id, err := strconv.ParseUint(value, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	reply, err := l.svcCtx.OpsRpc.RefundRechargeOrders(l.ctx, &ops.RefundRechargeOrdersRequest{
		TenantId: customerTenant(l.ctx), Ids: ids,
	})
	if err != nil {
		return nil, err
	}
	failed := reply.FailedOrderNos
	if failed == nil {
		failed = []string{}
	}
	return &types.RefundRechargeOrdersResp{Refunded: reply.Refunded, FailedOrderNos: failed}, nil
}

func (l *CustomerOrdersLogic) ListRefund(req *types.ListRefundOrdersReq) (*types.ListRefundOrdersResp, error) {
	reply, err := l.svcCtx.OpsRpc.ListRefundOrders(l.ctx, &ops.ListRefundOrdersRequest{
		TenantId: customerTenant(l.ctx), Keyword: req.Keyword, AuditRemark: req.AuditRemark, Status: req.Status,
		MinAmountFen: req.MinAmountFen, MaxAmountFen: req.MaxAmountFen, TimeField: req.TimeField,
		StartAtUnixMillis: req.StartAtUnixMillis, EndAtUnixMillis: req.EndAtUnixMillis,
		Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListRefundOrdersResp{Items: make([]types.RefundOrderResp, 0, len(reply.Items)), Total: strconv.FormatUint(reply.Total, 10)}
	for _, item := range reply.Items {
		out.Items = append(out.Items, toRefundOrderResp(item))
	}
	return out, nil
}

func toRefundOrderResp(item *ops.RefundOrder) types.RefundOrderResp {
	return types.RefundOrderResp{
		DbId: strconv.FormatUint(item.Id, 10), OrderNo: item.OrderNo, UserId: strconv.FormatUint(item.UserId, 10),
		UserNickname: item.Nickname, RealName: item.RealName, AlipayAccount: item.AlipayAccount,
		AmountFen: item.AmountFen, Status: refundStatusName(item.Status),
		CreatedAtUnixMillis: millisString(item.CreatedAtUnixMillis), CompletedAtUnixMillis: millisString(item.CompletedAtUnixMillis),
		ThirdPartyOrderId: item.ThirdPartyOrderId, RefundMerchantId: item.RefundMerchantId,
		Auditor: item.Auditor, FinanceAuditor: item.FinanceAuditor, AuditRemark: item.AuditRemark, ErrorMessage: item.ErrorMessage,
		Source: item.Source, SourceText: item.SourceText, ApplyReason: item.ApplyReason,
		AutoApproved: item.AutoApproved, AutoApprovedAtUnixMillis: millisString(item.AutoApprovedAtUnixMillis),
		AutoApproveAtUnixMillis: millisString(item.AutoApproveAtUnixMillis),
		AutoMode: item.AutoMode, AutoModeText: item.AutoModeText,
		BusinessType: item.BusinessType, BusinessTypeText: item.BusinessTypeText,
		WalletState: item.WalletState, WalletClawback: item.WalletClawback,
	}
}

func (l *CustomerOrdersLogic) OperateRefund(req *types.OperateRefundOrderReq) (*types.RefundOrderResp, error) {
	item, err := l.svcCtx.OpsRpc.OperateRefundOrder(l.ctx, &ops.OperateRefundOrderRequest{
		TenantId: customerTenant(l.ctx), Id: uint64(req.Id), Action: req.Action, Remark: req.Remark,
	})
	if err != nil {
		return nil, err
	}
	out := toRefundOrderResp(item)
	return &out, nil
}

func (l *CustomerOrdersLogic) GetRefundConfig() (*types.GetRefundAutoConfigResp, error) {
	config, err := l.svcCtx.OpsRpc.GetRefundAutoConfig(l.ctx, &ops.GetRefundAutoConfigRequest{TenantId: customerTenant(l.ctx)})
	if err != nil {
		return nil, err
	}
	return &types.GetRefundAutoConfigResp{Config: types.RefundAutoConfigResp{
		RemainingAmountFen: config.RemainingAmountFen, AuditLimitFen: config.AuditLimitFen,
		DelaySeconds: config.DelaySeconds, AlternateCount: config.AlternateCount, AlternateAmountFen: config.AlternateAmountFen,
	}}, nil
}

func (l *CustomerOrdersLogic) UpdateRefundConfig(req *types.UpdateRefundAutoConfigReq) (*types.GetRefundAutoConfigResp, error) {
	config, err := l.svcCtx.OpsRpc.UpdateRefundAutoConfig(l.ctx, &ops.UpdateRefundAutoConfigRequest{
		Config: &ops.RefundAutoConfig{
			TenantId: customerTenant(l.ctx), RemainingAmountFen: req.Config.RemainingAmountFen,
			AuditLimitFen: req.Config.AuditLimitFen, DelaySeconds: req.Config.DelaySeconds,
			AlternateCount: req.Config.AlternateCount, AlternateAmountFen: req.Config.AlternateAmountFen,
		},
	})
	if err != nil {
		return nil, err
	}
	return &types.GetRefundAutoConfigResp{Config: types.RefundAutoConfigResp{
		RemainingAmountFen: config.RemainingAmountFen, AuditLimitFen: config.AuditLimitFen,
		DelaySeconds: config.DelaySeconds, AlternateCount: config.AlternateCount, AlternateAmountFen: config.AlternateAmountFen,
	}}, nil
}
