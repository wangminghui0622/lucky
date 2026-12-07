package logic

import (
	"context"
	"strings"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListRiskRulesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRiskRulesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskRulesLogic {
	return &ListRiskRulesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRiskRulesLogic) ListRiskRules(in *base.ListRiskRulesRequest) (*base.ListRiskRulesReply, error) {
	tenant := riskTenant(l.ctx)
	q := `SELECT id, rule_no, scene, fact_key, op, expected_value, severity, action, enabled, created_at, updated_at
		FROM risk_rules WHERE tenant_id=?`
	args := []any{tenant}
	if scene := strings.ToUpper(strings.TrimSpace(in.Scene)); scene != "" {
		q += " AND scene=?"
		args = append(args, scene)
	}
	q += " ORDER BY id"
	var rows []riskRuleAdminRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(q, args...).Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &base.ListRiskRulesReply{Rules: make([]*base.RiskRule, 0, len(rows))}
	for _, row := range rows {
		out.Rules = append(out.Rules, toRiskRuleProto(row))
	}
	return out, nil
}
