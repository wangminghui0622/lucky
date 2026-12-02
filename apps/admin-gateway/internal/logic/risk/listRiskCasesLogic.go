package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/consoleauth"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRiskCasesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListRiskCasesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskCasesLogic {
	return &ListRiskCasesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func riskTenant(ctx context.Context) uint64 {
	if claims := consoleauth.ClaimsFrom(ctx); claims != nil && claims.TenantID > 0 {
		return claims.TenantID
	}
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func riskActor(ctx context.Context) uint64 {
	if claims := consoleauth.ClaimsFrom(ctx); claims != nil {
		return claims.ActorID
	}
	return 1
}

func (l *ListRiskCasesLogic) ListRiskCases(req *types.ListRiskCasesReq) (*types.ListRiskCasesResp, error) {
	reply, err := l.svcCtx.BaseRpc.ListRiskCases(l.ctx, &base.ListRiskCasesRequest{
		ActorId: uint64(req.ActorId), Status: base.RiskCaseStatus(req.Status),
		PageSize: uint32(req.PageSize), BeforeCreatedAtUnixMillis: req.BeforeCreatedAtUnixMillis,
		BeforeCaseId: req.BeforeCaseId, TenantId: riskTenant(l.ctx),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListRiskCasesResp{
		Cases:                         make([]types.RiskCaseSummary, 0, len(reply.Cases)),
		NextBeforeCreatedAtUnixMillis: formatRiskMillis(reply.NextBeforeCreatedAtUnixMillis),
		NextBeforeCaseId:              reply.NextBeforeCaseId,
	}
	for _, row := range reply.Cases {
		out.Cases = append(out.Cases, toRiskCaseSummary(row))
	}
	return out, nil
}
