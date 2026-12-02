package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponLedgerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCouponLedgerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponLedgerLogic {
	return &ListCouponLedgerLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListCouponLedgerLogic) ListCouponLedger(req *types.ListCouponLedgerReq) (*types.ListCouponLedgerResp, error) {
	reply, err := l.svcCtx.MarketingRpc.ListCouponLedger(l.ctx, &marketing.ListCouponLedgerRequest{
		TenantId: uint64(req.TenantId), EntryId: req.EntryId, UserCouponId: req.UserCouponId,
		UserId: req.UserId, OrderId: req.OrderId, Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListCouponLedgerResp{Entries: make([]types.CouponLedgerEntry, 0, len(reply.Entries)), Total: reply.Total}
	for _, entry := range reply.Entries {
		out.Entries = append(out.Entries, toCouponLedgerEntry(entry))
	}
	return out, nil
}
