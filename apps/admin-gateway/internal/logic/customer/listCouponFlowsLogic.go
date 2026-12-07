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

type ListCouponFlowsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListCouponFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponFlowsLogic {
	return &ListCouponFlowsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListCouponFlowsLogic) List(req *types.ListCouponFlowsReq) (*types.ListCouponFlowsResp, error) {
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
			return &types.ListCouponFlowsResp{Items: []types.CouponFlowItem{}, Total: "0"}, nil
		}
	}
	reply, err := l.svcCtx.OpsRpc.ListCouponFlows(l.ctx, &ops.ListCouponFlowsRequest{
		TenantId:          itemFlowTenant(l.ctx),
		StartAtUnixMillis: req.StartAtUnixMillis,
		EndAtUnixMillis:   req.EndAtUnixMillis,
		UserId:            req.UserId,
		Nickname:          req.Nickname,
		PhoneUserId:       phoneUserID,
		UserType:          req.UserType,
		CouponId:          req.CouponId,
		CouponKind:        req.CouponKind,
		CouponName:        req.CouponName,
		EventType:         req.EventType,
		Page:              uint32(req.Page),
		PageSize:          uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListCouponFlowsResp{
		Items: make([]types.CouponFlowItem, 0, len(reply.Items)),
		Total: strconv.FormatUint(reply.Total, 10),
	}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.CouponFlowItem{
			Id:                  strconv.FormatUint(item.Id, 10),
			CreatedAtUnixMillis: item.CreatedAtUnixMillis,
			UserCouponId:        strconv.FormatUint(item.UserCouponId, 10),
			CouponNo:            item.CouponNo,
			CouponKind:          item.CouponKind,
			CouponName:          item.CouponName,
			UserId:              strconv.FormatUint(item.UserId, 10),
			Nickname:            item.Nickname,
			EventType:           item.EventType,
			DiscountFen:         item.DiscountFen,
			OrderId:             item.OrderId,
			Remark:              item.Remark,
		})
	}
	return out, nil
}
