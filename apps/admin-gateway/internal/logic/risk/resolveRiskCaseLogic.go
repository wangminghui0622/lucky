// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ResolveRiskCaseLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 解决风控案件（risk.case:resolve；Idempotency-Key 幂等）
func NewResolveRiskCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveRiskCaseLogic {
	return &ResolveRiskCaseLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ResolveRiskCaseLogic) ResolveRiskCase(req *types.ResolveRiskCaseReq) (resp *types.RiskResp, err error) {
	// todo: add your logic here and delete this line

	return
}
