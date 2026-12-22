package assets

import (
	"context"

	"lucky/apps/admin-gateway/internal/consoleauth"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	assetspb "lucky/apps/assets/assets"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetPaymentRouteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewGetPaymentRouteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPaymentRouteLogic {
	return &GetPaymentRouteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func paymentRouteTenant(ctx context.Context) int64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return tenant
	}
	if claims := consoleauth.ClaimsFrom(ctx); claims != nil && claims.TenantID > 0 {
		return int64(claims.TenantID)
	}
	return 1
}

func paymentRouteToType(resp *assetspb.GetPaymentRoutePolicyResponse) *types.PaymentRouteResp {
	out := &types.PaymentRouteResp{Candidates: make([]types.PaymentRouteCandidateResp, 0)}
	if resp == nil {
		return out
	}
	if p := resp.Policy; p != nil {
		out.PolicyId = p.PolicyId
		out.Version = p.Version
		out.Channel = p.Channel
		out.Scene = p.Scene
		out.Mode = p.Mode
		out.PinnedProvider = p.PinnedProvider
		out.PinnedMerchantAccountId = p.PinnedMerchantAccountId
	}
	for _, c := range resp.Candidates {
		if c == nil {
			continue
		}
		out.Candidates = append(out.Candidates, types.PaymentRouteCandidateResp{
			CandidateId: c.CandidateId, PolicyId: c.PolicyId, Provider: c.Provider,
			MerchantAccountId: c.MerchantAccountId, Priority: c.Priority, Weight: c.Weight, Enabled: c.Enabled,
		})
	}
	return out
}

func (l *GetPaymentRouteLogic) GetPaymentRoute(req *types.GetPaymentRouteReq) (*types.PaymentRouteResp, error) {
	if req.Channel != 1 && req.Channel != 2 {
		return nil, status.Error(codes.InvalidArgument, "invalid channel")
	}
	if req.Scene < 1 || req.Scene > 3 {
		return nil, status.Error(codes.InvalidArgument, "invalid scene")
	}
	resp, err := l.svcCtx.AssetsRpc.GetPaymentRoutePolicy(l.ctx, &assetspb.GetPaymentRoutePolicyRequest{
		TenantId: paymentRouteTenant(l.ctx), Channel: int32(req.Channel), Scene: int32(req.Scene),
	})
	if err != nil {
		return nil, err
	}
	return paymentRouteToType(resp), nil
}
