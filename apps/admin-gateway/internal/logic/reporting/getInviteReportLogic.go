package reporting

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/identity/identity"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetInviteReportLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetInviteReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInviteReportLogic {
	return &GetInviteReportLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *GetInviteReportLogic) GetInviteReport(req *types.InviteReportReq) (*types.InviteReportResp, error) {
	var phoneUserID int64
	if phone := strings.TrimSpace(req.Phone); phone != "" {
		reply, err := l.svcCtx.IdentityRpc.FindUserPhoneExact(l.ctx, &identity.FindUserPhoneExactReq{
			TenantId: int64(reportingTenant(l.ctx)), Phone: phone,
		})
		if err != nil {
			return nil, err
		}
		phoneUserID = reply.UserId
		if phoneUserID == 0 {
			return &types.InviteReportResp{Rows: []types.InviteReportRowResp{}, Total: "0"}, nil
		}
	}
	reply, err := l.svcCtx.OpsRpc.GetInviteReport(l.ctx, &ops.InviteReportRequest{
		StartDate: req.StartDate, EndDate: req.EndDate, UserType: req.UserType,
		UserId: req.UserId, Nickname: req.Nickname, PhoneUserId: phoneUserID, Daily: req.Daily,
		Page: uint32(req.Page), PageSize: uint32(req.PageSize), TenantId: reportingTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := &types.InviteReportResp{
		Rows:  make([]types.InviteReportRowResp, 0, len(reply.Rows)),
		Total: strconv.FormatUint(reply.Total, 10),
	}
	for _, row := range reply.Rows {
		out.Rows = append(out.Rows, types.InviteReportRowResp{
			Date: row.Date, InviteeUserId: strconv.FormatUint(row.InviteeUserId, 10),
			InviteeNickname: row.InviteeNickname, InviterUserId: strconv.FormatUint(row.InviterUserId, 10),
			InviterNickname: row.InviterNickname, InviteeDrawAmountFen: row.InviteeDrawAmountFen,
		})
	}
	return out, nil
}
