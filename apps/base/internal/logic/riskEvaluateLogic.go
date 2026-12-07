package logic

import (
	"context"
	"fmt"
	"strings"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type RiskEvaluateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRiskEvaluateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RiskEvaluateLogic {
	return &RiskEvaluateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *RiskEvaluateLogic) RiskEvaluate(in *base.RiskEvaluateReq) (*base.RiskEvaluateResp, error) {
	tenant := riskTenant(l.ctx)
	requestID := strings.TrimSpace(in.RequestId)
	if requestID == "" || in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "request_id and user_id are required")
	}
	if in.AmountFen < 0 {
		return nil, status.Error(codes.InvalidArgument, "amount_fen must be >= 0")
	}
	caseNo := "rk_" + requestID
	decisionID := riskDecisionID(requestID)
	scene := strings.ToUpper(strings.TrimSpace(in.Scene))

	var existing struct {
		RuleNo    string `gorm:"column:rule_no"`
		Action    uint32 `gorm:"column:action"`
		RiskScore int32  `gorm:"column:risk_score"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT rule_no, action, risk_score FROM risk_cases
		WHERE tenant_id=? AND case_no=?`, tenant, caseNo).Scan(&existing)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected > 0 {
		action := base.RiskDecisionAction(existing.Action)
		reason := fmt.Sprintf("风控命中：%s", existing.RuleNo)
		return &base.RiskEvaluateResp{
			Passed: action == base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW ||
				action == base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE,
			CaseNo: caseNo, RuleNo: existing.RuleNo, Reason: reason,
			Action: action, RiskScore: existing.RiskScore,
			ReasonCodes: []string{existing.RuleNo}, DecisionId: decisionID,
		}, nil
	}

	var rules []riskRuleEvalRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, rule_no, fact_key, op, expected_value, severity, action
		FROM risk_rules WHERE tenant_id=? AND scene=? AND enabled=? ORDER BY id`,
		tenant, scene, riskRuleEnabled).Scan(&rules).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	facts := map[string]any{
		"amount_fen": in.AmountFen,
		"user_id":    in.UserId,
		"box_id":     in.BoxId,
		"device_id":  in.DeviceId,
	}
	for key, value := range in.NumericFeatures {
		facts[strings.ToLower(strings.TrimSpace(key))] = value
	}
	for key, value := range in.Context {
		facts[strings.ToLower(strings.TrimSpace(key))] = value
	}
	action := base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW
	riskScoreValue := int32(0)
	var reasonCodes []string
	caseRule := ""
	for _, rule := range rules {
		hit, err := evalRiskRule(rule, facts)
		if err != nil {
			// 错误规则不阻断交易，但记录日志，便于后台修正。
			l.Logger.Errorf("risk rule skipped: rule=%s err=%v request_id=%s", rule.RuleNo, err, requestID)
			continue
		}
		if !hit {
			continue
		}
		ruleAction := base.RiskDecisionAction(rule.Action)
		if ruleAction < base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW ||
			ruleAction > base.RiskDecisionAction_RISK_DECISION_ACTION_DENY {
			ruleAction = base.RiskDecisionAction_RISK_DECISION_ACTION_CHALLENGE
		}
		reasonCodes = append(reasonCodes, rule.RuleNo)
		score := riskScore(rule.Severity)
		if score > riskScoreValue {
			riskScoreValue = score
		}
		if ruleAction > action {
			action = ruleAction
			caseRule = rule.RuleNo
		} else if caseRule == "" {
			caseRule = rule.RuleNo
		}
	}
	if action == base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW {
		return &base.RiskEvaluateResp{
			Passed: true, Action: action, RiskScore: 0, DecisionId: decisionID,
		}, nil
	}
	if action == base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE {
		return &base.RiskEvaluateResp{
			Passed: true, Action: action, RiskScore: riskScoreValue,
			ReasonCodes: reasonCodes, DecisionId: decisionID,
			RuleNo: caseRule, Reason: "风控观察",
		}, nil
	}
	reason := fmt.Sprintf("风控命中：%s", caseRule)
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO risk_cases
			(case_no, decision_id, rule_no, scene, user_id, box_id, amount_fen, risk_score, action, status,
			 claimant, assigned_actor_id, resolution_code, resolution, created_at, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, '', 0, '', '', NOW(), NOW(), ?)
			ON DUPLICATE KEY UPDATE id=id`,
			caseNo, decisionID, caseRule, scene, in.UserId, in.BoxId, in.AmountFen,
			riskScoreValue, uint32(action), riskCaseStatusOpen, tenant).Error; err != nil {
			return err
		}
		return tx.Exec(`INSERT INTO risk_case_events
			(event_id, case_id, event_type, from_status, to_status, actor_id, resolution_code, occurred_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, 0, '', NOW(), ?)
			ON DUPLICATE KEY UPDATE event_id=event_id`,
			caseNo+":opened", caseNo, riskCaseEventTypeOpened,
			riskCaseStatusNone, riskCaseStatusOpen, tenant).Error
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &base.RiskEvaluateResp{
		Passed: false, CaseNo: caseNo, RuleNo: caseRule, Reason: reason,
		Action: action, RiskScore: riskScoreValue, ReasonCodes: reasonCodes, DecisionId: decisionID,
	}, nil
}
