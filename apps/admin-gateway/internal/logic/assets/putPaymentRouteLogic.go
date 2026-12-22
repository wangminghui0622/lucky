package assets

import (
	"context"

	"lucky/apps/admin-gateway/internal/consoleauth"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	assetspb "lucky/apps/assets/assets"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PutPaymentRouteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPutPaymentRouteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PutPaymentRouteLogic {
	return &PutPaymentRouteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PutPaymentRouteLogic) PutPaymentRoute(req *types.PutPaymentRouteReq) (*types.PaymentRouteResp, error) {
	if req.Channel != 1 && req.Channel != 2 {
		return nil, status.Error(codes.InvalidArgument, "invalid channel")
	}
	if req.Scene < 1 || req.Scene > 3 {
		return nil, status.Error(codes.InvalidArgument, "invalid scene")
	}
	candidates := make([]*assetspb.PaymentRouteCandidate, 0, len(req.Candidates))
	for _, c := range req.Candidates {
		candidates = append(candidates, &assetspb.PaymentRouteCandidate{
			Provider: c.Provider, MerchantAccountId: c.MerchantAccountId,
			Priority: c.Priority, Weight: c.Weight, Enabled: c.Enabled,
		})
	}
	operatorID := int64(0)
	if claims := consoleauth.ClaimsFrom(l.ctx); claims != nil {
		operatorID = int64(claims.ActorID)
	}
	resp, err := l.svcCtx.AssetsRpc.PutPaymentRoutePolicy(l.ctx, &assetspb.PutPaymentRoutePolicyRequest{
		Policy: &assetspb.PaymentRoutePolicy{
			PolicyId: req.PolicyId, TenantId: paymentRouteTenant(l.ctx),
			Channel: int32(req.Channel), Scene: int32(req.Scene), Mode: req.Mode,
			PinnedProvider: req.PinnedProvider, PinnedMerchantAccountId: req.PinnedMerchantAccountId,
			Version: req.ExpectedVersion,
		},
		Candidates: candidates, ExpectedVersion: req.ExpectedVersion, OperatorUserId: operatorID,
	})
	if err != nil {
		return nil, err
	}
	return paymentRouteToType(resp), nil
}
