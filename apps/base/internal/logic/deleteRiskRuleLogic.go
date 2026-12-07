package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type DeleteRiskRuleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewDeleteRiskRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *DeleteRiskRuleLogic {
	return &DeleteRiskRuleLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *DeleteRiskRuleLogic) DeleteRiskRule(in *base.DeleteRiskRuleRequest) (*base.DeleteRiskRuleReply, error) {
	if in.Id <= 0 {
		return nil, status.Error(codes.InvalidArgument, "id is required")
	}
	tenant := riskTenant(l.ctx)
	res := l.svcCtx.DB.WithContext(l.ctx).Table("risk_rules").
		Where("tenant_id = ? AND id = ?", tenant, in.Id).
		Delete(&riskRuleAdminRow{})
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return &base.DeleteRiskRuleReply{Deleted: false}, nil
	}
	return &base.DeleteRiskRuleReply{Deleted: true}, nil
}
