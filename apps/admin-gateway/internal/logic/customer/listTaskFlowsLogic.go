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

type ListTaskFlowsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListTaskFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTaskFlowsLogic {
	return &ListTaskFlowsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListTaskFlowsLogic) List(req *types.ListTaskFlowsReq) (*types.ListTaskFlowsResp, error) {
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
			return &types.ListTaskFlowsResp{Items: []types.TaskFlowItem{}, Total: "0"}, nil
		}
	}
	reply, err := l.svcCtx.OpsRpc.ListTaskFlows(l.ctx, &ops.ListTaskFlowsRequest{
		TenantId:          itemFlowTenant(l.ctx),
		StartAtUnixMillis: req.StartAtUnixMillis,
		EndAtUnixMillis:   req.EndAtUnixMillis,
		UserId:            req.UserId,
		Nickname:          req.Nickname,
		PhoneUserId:       phoneUserID,
		Period:            req.Period,
		TaskId:            req.TaskId,
		TaskName:          req.TaskName,
		Page:              uint32(req.Page),
		PageSize:          uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListTaskFlowsResp{
		Items: make([]types.TaskFlowItem, 0, len(reply.Items)),
		Total: strconv.FormatUint(reply.Total, 10),
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.TaskFlowItem{
			UserId:                strconv.FormatUint(item.UserId, 10),
			Nickname:              item.Nickname,
			UpdatedAtUnixMillis:   item.UpdatedAtUnixMillis,
			Period:                item.Period,
			TaskId:                strconv.FormatUint(item.TaskId, 10),
			TaskKey:               item.TaskKey,
			TaskName:              item.TaskName,
			Status:                item.Status,
			CompletedAtUnixMillis: item.CompletedAtUnixMillis,
			RewardTemplateId:      item.RewardTemplateId,
			RewardCount:           item.RewardCount,
			Amount:                item.Amount,
			Target:                item.Target,
			ClaimedCount:          item.ClaimedCount,
			PeriodKey:             item.PeriodKey,
		})
	}
	return out, nil
}
