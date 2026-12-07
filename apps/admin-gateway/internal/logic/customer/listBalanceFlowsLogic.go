package customer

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

type ListBalanceFlowsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListBalanceFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBalanceFlowsLogic {
	return &ListBalanceFlowsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListBalanceFlowsLogic) List(req *types.ListBalanceFlowsReq) (*types.ListBalanceFlowsResp, error) {
	var phoneUserID int64
	if phone := strings.TrimSpace(req.Phone); phone != "" {
		reply, err := l.svcCtx.IdentityRpc.FindUserPhoneExact(l.ctx, &identity.FindUserPhoneExactReq{
			TenantId: int64(itemFlowTenant(l.ctx)), Phone: phone,
		})
		if err != nil {
			return nil, err
		}
		phoneUserID = reply.UserId
		if phoneUserID == 0 {
			return &types.ListBalanceFlowsResp{Items: []types.BalanceFlowItem{}, Total: "0"}, nil
		}
	}
	reply, err := l.svcCtx.OpsRpc.ListBalanceFlows(l.ctx, &ops.ListBalanceFlowsRequest{
		TenantId:          itemFlowTenant(l.ctx),
		StartAtUnixMillis: req.StartAtUnixMillis,
		EndAtUnixMillis:   req.EndAtUnixMillis,
		UserId:            req.UserId,
		Nickname:          req.Nickname,
		PhoneUserId:       phoneUserID,
		UserType:          req.UserType,
		WalletKind:        req.WalletKind,
		Project:           req.Project,
		ProjectName:       req.ProjectName,
		Direction:         req.Direction,
		MinAmountFen:      req.MinAmountFen,
		HasMinAmount:      req.HasMinAmount,
		MaxAmountFen:      req.MaxAmountFen,
		HasMaxAmount:      req.HasMaxAmount,
		Page:              uint32(req.Page),
		PageSize:          uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListBalanceFlowsResp{
		Items:          make([]types.BalanceFlowItem, 0, len(reply.Items)),
		Total:          strconv.FormatUint(reply.Total, 10),
		TotalAmountFen: reply.TotalAmountFen,
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.BalanceFlowItem{
			Id:                    strconv.FormatUint(item.Id, 10),
			LedgerNo:              item.LedgerNo,
			CreatedAtUnixMillis:   item.CreatedAtUnixMillis,
			CompletedAtUnixMillis: item.CompletedAtUnixMillis,
			UserId:                strconv.FormatUint(item.UserId, 10),
			Nickname:              item.Nickname,
			Project:               item.Project,
			ProjectName:           item.ProjectName,
			ThirdPartyOrderId:     item.ThirdPartyOrderId,
			RechargeTarget:        item.RechargeTarget,
			BalanceBeforeFen:      item.BalanceBeforeFen,
			BalanceAfterFen:       item.BalanceAfterFen,
			AmountFen:             item.AmountFen,
			WalletKind:            item.WalletKind,
			Direction:             item.Direction,
			Remark:                item.Remark,
		})
	}
	return out, nil
}
