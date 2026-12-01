// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package risk

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRiskCasesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 风控案件列表（risk.case:list；游标分页）
func NewListRiskCasesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskCasesLogic {
	return &ListRiskCasesLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ListRiskCasesLogic) ListRiskCases(req *types.ListRiskCasesReq) (resp *types.ListRiskCasesResp, err error) {
	// todo: add your logic here and delete this line

	return
}
