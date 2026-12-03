package customer

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/identity/identity"
	"lucky/apps/ops/ops"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListItemFlowsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListItemFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListItemFlowsLogic {
	return &ListItemFlowsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func itemFlowTenant(ctx context.Context) uint64 {
	if value, err := tenantctx.FromContext(ctx); err == nil && value > 0 {
		return uint64(value)
	}
	return 1
}

func (l *ListItemFlowsLogic) List(req *types.ListItemFlowsReq) (*types.ListItemFlowsResp, error) {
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
			return &types.ListItemFlowsResp{Items: []types.ItemFlowResp{}, Total: "0"}, nil
		}
	}
	projects := make([]string, 0)
	for _, value := range strings.Split(req.Projects, ",") {
		if trimmed := strings.TrimSpace(value); trimmed != "" {
			projects = append(projects, trimmed)
		}
	}
	reply, err := l.svcCtx.OpsRpc.ListItemFlows(l.ctx, &ops.ListItemFlowsRequest{
		TenantId: itemFlowTenant(l.ctx), StartAtUnixMillis: req.StartAtUnixMillis, EndAtUnixMillis: req.EndAtUnixMillis,
		UserId: req.UserId, Nickname: req.Nickname, PhoneUserId: phoneUserID, UserType: req.UserType,
		Channel: req.Channel, Projects: projects, ProjectName: req.ProjectName,
		MinBalanceFen: req.MinBalanceFen, MaxBalanceFen: req.MaxBalanceFen,
		MinCostFen: req.MinCostFen, MaxCostFen: req.MaxCostFen,
		Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListItemFlowsResp{Items: make([]types.ItemFlowResp, 0, len(reply.Items)), Total: strconv.FormatUint(reply.Total, 10)}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.ItemFlowResp{
			Id: strconv.FormatUint(item.Id, 10), UserId: strconv.FormatUint(item.UserId, 10), Nickname: item.Nickname,
			Project: item.Project, ProjectName: item.ProjectName, ItemName: item.ItemName, Quantity: item.Quantity,
			PrizeType: item.PrizeType, BalanceDeltaFen: item.BalanceDeltaFen, CostFen: item.CostFen,
			Channel: item.Channel, CreatedAtUnixMillis: strconv.FormatInt(item.CreatedAtUnixMillis, 10),
		})
	}
	return out, nil
}
