package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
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
	scene := strings.ToUpper(strings.TrimSpace(in.Scene))
	if scene == "" {
		return nil, status.Error(codes.InvalidArgument, "scene is required")
	}
	input := riskInput{
		RequestID: requestID, SceneCode: scene, TenantID: tenant,
		UserID: uint64(in.UserId), DeviceID: uint64(in.DeviceId),
		NumericFeatures: normalizeNumericFeatures(in.NumericFeatures),
		Context:         normalizeRiskContext(in.Context),
	}
	decisionID := riskDecisionID(input)
	requestHash := riskRequestHash(input)

	if response, found, err := l.replayDecision(tenant, decisionID, requestHash); err != nil {
		return nil, err
	} else if found {
		return response, nil
	}

	primary, err := l.evaluatePrimary(tenant, input, in.BoxId, in.AmountFen)
	if err != nil {
		return nil, err
	}
	canaryDecision, canaryBlob, err := evaluateRiskCanary(l.ctx, l.svcCtx.DB, tenant, input, primary)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	shadowBlob, err := evaluateRiskShadow(l.ctx, l.svcCtx.DB, tenant, input, canaryDecision)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if err := l.persistDecision(tenant, in, canaryDecision, requestHash, canaryBlob, shadowBlob); err != nil {
		if response, found, replayErr := l.replayDecision(tenant, decisionID, requestHash); replayErr == nil && found {
			return response, nil
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	return riskResponse(canaryDecision), nil
}

func (l *RiskEvaluateLogic) replayDecision(tenant uint64, decisionID, requestHash string) (*base.RiskEvaluateResp, bool, error) {
	var row struct {
		RequestHash  string `gorm:"column:request_hash"`
		DecisionBlob []byte `gorm:"column:decision_blob"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("risk_decision_logs").
		Select("request_hash, decision_blob").
		Where("tenant_id = ? AND decision_id = ?", tenant, decisionID).
		Limit(1).
		Scan(&row)
	if res.Error != nil {
		return nil, false, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return nil, false, nil
	}
	if row.RequestHash != requestHash {
		return nil, false, status.Error(codes.FailedPrecondition, "risk idempotency conflict")
	}
	var decision riskDecision
	if err := json.Unmarshal(row.DecisionBlob, &decision); err != nil {
		return nil, false, status.Error(codes.Internal, "risk decision replay failed")
	}
	return riskResponse(decision), true, nil
}

func (l *RiskEvaluateLogic) evaluatePrimary(tenant uint64, in riskInput, boxID, amountFen int64) (riskDecision, error) {
	var rules []riskRuleEvalRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("risk_rules").
		Select("id, rule_no, fact_key, op, expected_value, severity, action").
		Where("tenant_id = ? AND scene = ? AND enabled = ?", tenant, in.SceneCode, riskRuleEnabled).
		Order("id").
		Scan(&rules).Error; err != nil {
		return riskDecision{}, status.Error(codes.Internal, err.Error())
	}
	facts := map[string]any{
		"amount_fen": amountFen,
		"user_id":    int64(in.UserID),
		"box_id":     boxID,
		"device_id":  int64(in.DeviceID),
	}
	for key, value := range in.NumericFeatures {
		facts[key] = value
	}
	for key, value := range in.Context {
		facts[key] = value
	}
	decision := riskDecision{
		ID: riskDecisionID(in), Action: base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW,
		PolicyID: "baseline", PolicyVersion: 1, DecidedAt: time.Now().UTC(),
	}
	for _, rule := range rules {
		hit, err := evalRiskRule(rule, facts)
		if err != nil {
			l.Logger.Errorf("risk rule skipped: rule=%s err=%v request_id=%s", rule.RuleNo, err, in.RequestID)
			continue
		}
		if !hit {
			continue
		}
		ruleAction := base.RiskDecisionAction(rule.Action)
		if ruleAction < base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW || ruleAction > base.RiskDecisionAction_RISK_DECISION_ACTION_DENY {
			ruleAction = base.RiskDecisionAction_RISK_DECISION_ACTION_CHALLENGE
		}
		if ruleAction > decision.Action {
			decision.Action = ruleAction
		}
		if score := riskScore(rule.Severity); score > decision.Score {
			decision.Score = score
		}
		decision.Reasons = append(decision.Reasons, rule.RuleNo)
	}
	return decision, nil
}

func (l *RiskEvaluateLogic) persistDecision(tenant uint64, in *base.RiskEvaluateReq, decision riskDecision, requestHash string, canaryBlob, shadowBlob json.RawMessage) error {
	reasons, _ := json.Marshal(decision.Reasons)
	blob, _ := json.Marshal(decision)
	return l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		logRow := struct {
			ID            uint64    `gorm:"column:id;primaryKey"`
			TenantID      uint64    `gorm:"column:tenant_id"`
			DecisionID    string    `gorm:"column:decision_id"`
			RequestID     string    `gorm:"column:request_id"`
			RequestHash   string    `gorm:"column:request_hash"`
			SceneCode     string    `gorm:"column:scene_code"`
			UserID        int64     `gorm:"column:user_id"`
			DeviceID      int64     `gorm:"column:device_id"`
			Action        uint32    `gorm:"column:action"`
			RiskScore     int32     `gorm:"column:risk_score"`
			ReasonCodes   string    `gorm:"column:reason_codes"`
			PolicyID      string    `gorm:"column:policy_id"`
			PolicyVersion uint32    `gorm:"column:policy_version"`
			DecisionBlob  string    `gorm:"column:decision_blob"`
			CanaryBlob    *string   `gorm:"column:canary_blob"`
			ShadowBlob    *string   `gorm:"column:shadow_blob"`
			DecidedAt     time.Time `gorm:"column:decided_at"`
		}{
			CanaryBlob: nullableJSONPointer(canaryBlob), ShadowBlob: nullableJSONPointer(shadowBlob),
			TenantID: tenant, DecisionID: decision.ID, RequestID: in.RequestId,
			RequestHash: requestHash, SceneCode: strings.ToUpper(strings.TrimSpace(in.Scene)),
			UserID: in.UserId, DeviceID: in.DeviceId, Action: uint32(decision.Action),
			RiskScore: decision.Score, ReasonCodes: string(reasons), PolicyID: decision.PolicyID,
			PolicyVersion: decision.PolicyVersion, DecisionBlob: string(blob),
			DecidedAt: decision.DecidedAt,
		}
		if err := tx.Table("risk_decision_logs").Create(&logRow).Error; err != nil {
			return err
		}
		decisionLogID := logRow.ID
		if err := upsertRiskEligibilityFacts(tx, tenant, in.UserId, in.DeviceId, decision, decisionLogID); err != nil {
			return err
		}
		if decision.Action != base.RiskDecisionAction_RISK_DECISION_ACTION_REVIEW {
			return nil
		}
		caseID := "case_" + decision.ID
		ruleNo := ""
		if len(decision.Reasons) > 0 {
			ruleNo = decision.Reasons[0]
		}
		if err := tx.Table("risk_cases").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"id": gorm.Expr("id")})}).
			Create(map[string]any{
				"case_no": caseID, "decision_id": decision.ID, "rule_no": ruleNo,
				"scene": strings.ToUpper(strings.TrimSpace(in.Scene)), "user_id": in.UserId,
				"box_id": in.BoxId, "amount_fen": in.AmountFen, "risk_score": decision.Score,
				"action": uint32(decision.Action), "status": riskCaseStatusOpen,
				"claimant": "", "assigned_actor_id": 0, "resolution_code": "", "resolution": "",
				"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error; err != nil {
			return err
		}
		return tx.Table("risk_case_events").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"event_id": gorm.Expr("event_id")})}).
			Create(map[string]any{
				"event_id": caseID + ":opened", "case_id": caseID, "event_type": riskCaseEventTypeOpened,
				"from_status": riskCaseStatusNone, "to_status": riskCaseStatusOpen, "actor_id": 0,
				"resolution_code": "", "occurred_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error
	})
}

func riskResponse(decision riskDecision) *base.RiskEvaluateResp {
	passed := decision.Action == base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW ||
		decision.Action == base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE
	ruleNo := ""
	reason := ""
	if len(decision.Reasons) > 0 {
		ruleNo = decision.Reasons[0]
	}
	if !passed {
		reason = fmt.Sprintf("风控命中：%s", ruleNo)
	} else if decision.Action == base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE {
		reason = "风控观察"
	}
	caseNo := ""
	if decision.Action == base.RiskDecisionAction_RISK_DECISION_ACTION_REVIEW {
		caseNo = "case_" + decision.ID
	}
	return &base.RiskEvaluateResp{
		Passed: passed, CaseNo: caseNo, RuleNo: ruleNo, Reason: reason,
		Action: decision.Action, RiskScore: decision.Score, ReasonCodes: decision.Reasons,
		DecisionId: decision.ID, PolicyId: decision.PolicyID, PolicyVersion: decision.PolicyVersion,
		DecidedAtUnixMillis: decision.DecidedAt.UnixMilli(),
	}
}

func normalizeNumericFeatures(in map[string]int64) map[string]int64 {
	out := make(map[string]int64, len(in))
	for key, value := range in {
		key = strings.ToLower(strings.TrimSpace(key))
		if key != "" {
			out[key] = value
		}
	}
	return out
}

func normalizeRiskContext(in map[string]string) map[string]string {
	out := make(map[string]string, len(in))
	for key, value := range in {
		key = strings.ToLower(strings.TrimSpace(key))
		if key != "" {
			out[key] = value
		}
	}
	return out
}

func nullableJSONPointer(raw json.RawMessage) *string {
	if len(raw) == 0 {
		return nil
	}
	value := string(raw)
	return &value
}
