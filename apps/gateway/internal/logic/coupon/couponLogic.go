package coupon

import (
	"context"
	"strconv"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/userctx"
)

type CouponLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCouponLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CouponLogic {
	return &CouponLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func couponUser(ctx context.Context) (int64, error) {
	userID, ok := userctx.FromContext(ctx)
	if !ok || userID <= 0 {
		return 0, status.Error(codes.Unauthenticated, "unauthorized")
	}
	return userID, nil
}

func (l *CouponLogic) List() (*types.CouponListResp, error) {
	userID, err := couponUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MarketingRpc.ListUserCoupons(l.ctx, &marketing.ListUserCouponsReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.CouponListResp{List: make([]types.CouponItem, 0, len(resp.Items))}
	for _, item := range resp.Items {
		out.List = append(out.List, types.CouponItem{
			Id: item.Id, CouponNo: item.CouponNo, TemplateNo: item.TemplateNo,
			Name: item.Name, Kind: item.Kind, Value: item.Value, MinGross: strconv.FormatInt(item.MinGross, 10),
			Status: item.Status, ExpiresAt: item.ExpiresAt, Usable: item.Usable,
		})
	}
	return out, nil
}

func (l *CouponLogic) ListTemplates() (*types.CouponTemplateListResp, error) {
	userID, err := couponUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MarketingRpc.ListCouponTemplates(l.ctx, &marketing.ListCouponTemplatesReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.CouponTemplateListResp{List: make([]types.CouponTemplateItem, 0, len(resp.Items))}
	for _, item := range resp.Items {
		out.List = append(out.List, types.CouponTemplateItem{
			Id: item.Id, TemplateNo: item.TemplateNo, Name: item.Name,
			Kind: item.Kind, Value: item.Value, MinGross: strconv.FormatInt(item.MinGross, 10), Claimed: item.Claimed,
		})
	}
	return out, nil
}

func (l *CouponLogic) Claim(req *types.ClaimCouponReq) (*types.ClaimCouponResp, error) {
	userID, err := couponUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.MarketingRpc.ClaimCoupon(l.ctx, &marketing.ClaimCouponReq{
		UserId: userID, TemplateNo: req.TemplateNo, ClaimRequestId: uuid.NewString(),
	})
	if err != nil {
		return nil, err
	}
	return &types.ClaimCouponResp{CouponNo: resp.CouponNo}, nil
}
