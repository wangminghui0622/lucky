package logic

import (
	"context"
	"strings"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("risk_rules").
		Where("tenant_id = ? AND rule_no = ? AND id <> ?", tenant, ruleNo, in.Id).
		Count(&duplicate).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if duplicate > 0 {
		return nil, status.Error(codes.AlreadyExists, "规则编号已存在")
	}

	var id int64
	if in.Id > 0 {
		res := l.svcCtx.DB.WithContext(l.ctx).Table("risk_rules").
			Where("tenant_id = ? AND id = ?", tenant, in.Id).
			Updates(map[string]any{
				"rule_no": ruleNo, "scene": scene, "fact_key": factKey, "op": op,
				"expected_value": expected, "severity": severity, "action": action,
				"enabled": enabled, "updated_at": gorm.Expr("NOW()"),
			})
		if res.Error != nil {
			return nil, status.Error(codes.Internal, res.Error.Error())
		}
		if res.RowsAffected == 0 {
			return nil, status.Error(codes.NotFound, "规则不存在")
		}
		id = in.Id
	} else {
		row := riskRuleAdminRow{
			RuleNo: ruleNo, Scene: scene, FactKey: factKey, Op: op, ExpectedValue: expected,
			Severity: severity, Action: action, Enabled: enabled,
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("risk_rules").Create(&row).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		id = row.ID
	}

	var row riskRuleAdminRow
	res := l.svcCtx.DB.WithContext(l.ctx).Table("risk_rules").
		Select("id, rule_no, scene, fact_key, op, expected_value, severity, action, enabled, created_at, updated_at").
		Where("tenant_id = ? AND id = ?", tenant, id).
		Limit(1).
		Find(&row)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "规则不存在")
	}
	return toRiskRuleProto(row), nil
}
