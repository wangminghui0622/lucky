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

type SaveRiskRuleLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveRiskRuleLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveRiskRuleLogic {
	return &SaveRiskRuleLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *SaveRiskRuleLogic) SaveRiskRule(in *base.SaveRiskRuleRequest) (*base.RiskRule, error) {
	if err := normalizeRiskRule(in); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	tenant := riskTenant(l.ctx)
	ruleNo := strings.TrimSpace(in.RuleNo)
	scene := strings.ToUpper(strings.TrimSpace(in.Scene))
	factKey := strings.ToLower(strings.TrimSpace(in.FactKey))
	op := strings.ToLower(strings.TrimSpace(in.Op))
	expected := strings.TrimSpace(in.ExpectedValue)
	severity := strings.ToUpper(strings.TrimSpace(in.Severity))
	action := uint32(in.Action)
	enabled := riskRuleDisabled
	if in.Enabled {
		enabled = riskRuleEnabled
	}

	var duplicate int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) FROM risk_rules
		WHERE tenant_id=? AND rule_no=? AND id<>?`, tenant, ruleNo, in.Id).Scan(&duplicate).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if duplicate > 0 {
		return nil, status.Error(codes.AlreadyExists, "规则编号已存在")
	}

	var id int64
	if in.Id > 0 {
		res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE risk_rules
			SET rule_no=?, scene=?, fact_key=?, op=?, expected_value=?, severity=?, action=?, enabled=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`,
			ruleNo, scene, factKey, op, expected, severity, action, enabled, tenant, in.Id)
		if res.Error != nil {
			return nil, status.Error(codes.Internal, res.Error.Error())
		}
		if res.RowsAffected == 0 {
			return nil, status.Error(codes.NotFound, "规则不存在")
		}
		id = in.Id
	} else {
		res := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO risk_rules
			(rule_no, scene, fact_key, op, expected_value, severity, action, enabled, created_at, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), ?)`,
			ruleNo, scene, factKey, op, expected, severity, action, enabled, tenant)
		if res.Error != nil {
			return nil, status.Error(codes.Internal, res.Error.Error())
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT LAST_INSERT_ID()`).Scan(&id).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
	}

	var row riskRuleAdminRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, rule_no, scene, fact_key, op, expected_value, severity, action, enabled, created_at, updated_at
		FROM risk_rules WHERE tenant_id=? AND id=?`, tenant, id).Scan(&row).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if row.ID == 0 {
		return nil, status.Error(codes.NotFound, "规则不存在")
	}
	return toRiskRuleProto(row), nil
}
