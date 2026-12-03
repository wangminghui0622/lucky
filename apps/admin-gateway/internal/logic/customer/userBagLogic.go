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

type UserBagLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUserBagLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UserBagLogic {
	return &UserBagLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UserBagLogic) List(req *types.ListUserBagItemsReq) (*types.ListUserBagItemsResp, error) {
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
			return &types.ListUserBagItemsResp{Items: []types.UserBagItemResp{}, Total: "0"}, nil
		}
	}
	reply, err := l.svcCtx.OpsRpc.ListUserBagItems(l.ctx, &ops.ListUserBagItemsRequest{
		TenantId: itemFlowTenant(l.ctx), UserId: req.UserId, Nickname: req.Nickname,
		PhoneUserId: phoneUserID, UserType: req.UserType, Channel: req.Channel,
		ItemName: req.ItemName, Status: req.Status, MinCostFen: req.MinCostFen,
		MaxCostFen: req.MaxCostFen, Sort: req.Sort, Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListUserBagItemsResp{Items: make([]types.UserBagItemResp, 0, len(reply.Items)), Total: strconv.FormatUint(reply.Total, 10)}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.UserBagItemResp{
			Id: strconv.FormatUint(item.Id, 10), UserId: strconv.FormatUint(item.UserId, 10),
			Nickname: item.Nickname, ItemName: item.ItemName, Level: item.Level, Status: item.Status,
			CoverUrl: item.CoverUrl, CostFen: item.CostFen, Channel: item.Channel,
			CreatedAtUnixMillis: strconv.FormatInt(item.CreatedAtUnixMillis, 10),
		})
	}
	return out, nil
}

func (l *UserBagLogic) Recycle(req *types.RecycleUserBagItemsReq) (*types.RecycleUserBagItemsResp, error) {
	ids := make([]uint64, 0, len(req.Ids))
	for _, value := range req.Ids {
		if id, err := strconv.ParseUint(value, 10, 64); err == nil {
			ids = append(ids, id)
		}
	}
	reply, err := l.svcCtx.OpsRpc.RecycleUserBagItems(l.ctx, &ops.RecycleUserBagItemsRequest{
		TenantId: itemFlowTenant(l.ctx), Ids: ids,
	})
	if err != nil {
		return nil, err
	}
	return &types.RecycleUserBagItemsResp{Recycled: reply.Recycled}, nil
}
