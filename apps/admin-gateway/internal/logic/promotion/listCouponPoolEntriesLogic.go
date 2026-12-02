package promotion

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponPoolEntriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCouponPoolEntriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponPoolEntriesLogic {
	return &ListCouponPoolEntriesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListCouponPoolEntriesLogic) ListCouponPoolEntries(req *types.ListCouponPoolEntriesReq) (*types.ListCouponPoolEntriesResp, error) {
	reply, err := l.svcCtx.MarketingRpc.ListCouponPoolEntries(l.ctx, &marketing.ListCouponPoolEntriesRequest{
		TenantId: uint64(req.TenantId), Page: req.Page, PageSize: req.PageSize,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListCouponPoolEntriesResp{Entries: make([]types.CouponPoolEntry, 0, len(reply.Entries)), Total: reply.Total}
	for _, entry := range reply.Entries {
		out.Entries = append(out.Entries, toCouponPoolEntry(entry))
	}
	return out, nil
}
