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

type ListStoredValueRefundsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListStoredValueRefundsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListStoredValueRefundsLogic {
	return &ListStoredValueRefundsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListStoredValueRefundsLogic) List(req *types.ListStoredValueRefundsReq) (*types.ListStoredValueRefundsResp, error) {
	tenant := uint64(1)
	if value, err := tenantctx.FromContext(l.ctx); err == nil && value > 0 {
		tenant = uint64(value)
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	pageSize := req.PageSize
	if pageSize <= 0 {
		pageSize = 20
	}
	reply, err := l.svcCtx.OpsRpc.ListStoredValueRefunds(l.ctx, &ops.ListStoredValueRefundsRequest{
		TenantId: tenant, CreatedFromMillis: req.CreatedFromMillis, CreatedToMillis: req.CreatedToMillis,
		RefundedFromMillis: req.RefundedFromMillis, RefundedToMillis: req.RefundedToMillis,
		OrderId: req.OrderId, UserId: req.UserId, AccountType: req.AccountType, Status: req.Status,
		Page: uint32(page), PageSize: uint32(pageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListStoredValueRefundsResp{
		Items: make([]types.StoredValueRefundResp, 0, len(reply.Items)),
		Total: strconv.FormatUint(reply.Total, 10),
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.StoredValueRefundResp{
			Id: strconv.FormatUint(item.Id, 10), OrderNo: item.OrderNo,
			UserId: strconv.FormatUint(item.UserId, 10), Nickname: item.Nickname,
			AmountFen: item.AmountFen, AccountType: item.AccountType, AccountNo: item.AccountNo,
			Status: item.Status, CreatedAtUnixMillis: strconv.FormatInt(item.CreatedAtUnixMillis, 10),
			RefundedAtUnixMillis: formatStoredRefundMillis(item.RefundedAtUnixMillis), Remark: item.Remark,
		})
	}
	return out, nil
}

func formatStoredRefundMillis(value int64) string {
	if value <= 0 {
		return ""
	}
	return strconv.FormatInt(value, 10)
}
