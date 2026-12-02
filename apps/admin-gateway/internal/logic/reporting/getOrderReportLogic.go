package reporting

import (
	"context"
	"strings"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/identity/identity"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetOrderReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetOrderReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrderReportLogic {
	return &GetOrderReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetOrderReportLogic) GetOrderReport(req *types.OrderReportReq) (*types.OrderReportResp, error) {
	var phoneUserId int64
	if phone := strings.TrimSpace(req.Phone); phone != "" {
		tenant := uint64(1)
		if value, err := tenantctx.FromContext(l.ctx); err == nil && value > 0 {
			tenant = uint64(value)
		}
		reply, err := l.svcCtx.IdentityRpc.FindUserPhoneExact(l.ctx, &identity.FindUserPhoneExactReq{
			TenantId: int64(tenant), Phone: phone,
		})
		if err != nil {
			return nil, err
		}
		phoneUserId = reply.UserId
		if phoneUserId == 0 {
			return &types.OrderReportResp{Rows: []types.OrderReportRow{}}, nil
		}
	}
	reply, err := l.svcCtx.OpsRpc.GetOrderReport(l.ctx, &ops.OrderReportRequest{
		StartDate: req.StartDate, EndDate: req.EndDate,
		UserId: req.UserId, Nickname: req.Nickname, PhoneUserId: phoneUserId,
	})
	if err != nil {
		return nil, err
	}
	out := &types.OrderReportResp{Rows: make([]types.OrderReportRow, 0, len(reply.Rows))}
	for _, row := range reply.Rows {
		out.Rows = append(out.Rows, types.OrderReportRow{
			Date: row.Date, UserId: row.UserId, Nickname: row.Nickname, CostFen: row.CostFen,
		})
	}
	return out, nil
}
