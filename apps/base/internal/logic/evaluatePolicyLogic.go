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
	"gorm.io/gorm/clause"
)

type EvaluatePolicyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewEvaluatePolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *EvaluatePolicyLogic {
	return &EvaluatePolicyLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *EvaluatePolicyLogic) EvaluatePolicy(in *base.EvaluatePolicyReq) (*base.EvaluatePolicyResp, error) {
	tenant := eligibilityTenant(l.ctx)
	requestID := strings.TrimSpace(in.RequestId)
	if requestID == "" || in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "request_id and user_id are required")
	}
	decisionNo := "d_" + requestID
	scene := strings.ToUpper(strings.TrimSpace(in.Scene))
	sceneNo := sceneValue(scene)
	if sceneNo == 0 {
		return &base.EvaluatePolicyResp{Allowed: true}, nil
	}

	// 同一 request_id 只落一条决策，重复请求直接返回首次结果。
	var existing struct {
		Result   int32  `gorm:"column:result"`
		PolicyNo string `gorm:"column:policy_no"`
		Reason   string `gorm:"column:reason"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("eligibility_decision_logs").
		Select("result, policy_no, reason").
		Where("tenant_id = ? AND decision_no = ?", tenant, decisionNo).
		Limit(1).
		Scan(&existing)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected > 0 {
		if existing.Result == eligibilityDecisionRejected {
			return nil, status.Error(codes.Aborted, existing.Reason)
		}
		return &base.EvaluatePolicyResp{Allowed: true, PolicyNo: existing.PolicyNo}, nil
	}

	providedFacts := factValueMap(in.Facts)
	if in.PolicyId > 0 {
		return l.evaluateBoundPolicy(tenant, in, scene, sceneNo, decisionNo, providedFacts)
	}

	var policies []eligibilityPolicyEvalRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("eligibility_policies AS p").
		Select("p.id, p.policy_code, p.name, v.version, v.combination, v.required_facts").
		Joins("JOIN eligibility_policy_versions AS v ON v.tenant_id = p.tenant_id AND v.policy_id = p.id AND v.version = p.current_version").
		Where("p.tenant_id = ? AND v.status = ? AND v.scene = ?", tenant, policyStatusPublished, sceneNo).
		Order("p.id").
		Scan(&policies).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	// 只加载当前 scene 下已发布策略真正声明需要的事实，避免每次购买都查全部业务库。
	neededFacts := make(map[string]bool)
	for _, policy := range policies {
		for _, key := range parseRequiredFacts(policy.RequiredFacts) {
			neededFacts[key] = true
		}
	}
	facts := loadEligibilityFacts(l.ctx, l.svcCtx, int64(tenant), in.UserId, in.BoxId, scene, neededFacts)
	mergeFacts(facts, providedFacts)
	var passPolicy string
	var denyPolicy string
	var denyReason string
	evaluated := 0
	for _, policy := range policies {
		required := parseRequiredFacts(policy.RequiredFacts)
		missing := ""
		for _, key := range required {
			if _, ok := facts[key]; !ok {
				missing = key
				break
			}
		}
		if missing != "" {
			// 事实尚未接入时跳过该策略，避免占位/展示策略阻断真实交易。
			// 策略真正上线前应补齐对应事实。
			l.Logger.Infof("eligibility policy skipped: policy=%s missing_fact=%s request_id=%s", policy.Code, missing, requestID)
			continue
		}

		var rules []eligibilityRuleEvalRow
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("eligibility_policy_rules").
			Select("rule_id, expression, failure_code").
			Where("tenant_id = ? AND policy_id = ? AND policy_version = ?", tenant, policy.ID, policy.Version).
			Order("sort_order").
			Scan(&rules).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}

		passed, failureCode, evalErr := evalPolicyRules(policy.Combination, rules, facts)
		if evalErr != nil {
			// 表达式暂不支持时跳过策略，宁可放行也不让错误配置阻断支付。
			l.Logger.Errorf("eligibility policy skipped: policy=%s err=%v request_id=%s", policy.Code, evalErr, requestID)
			continue
		}
		evaluated++
		if passed {
			// 同一场景存在多个策略时按“任一策略通过即放行”处理，
			// 便于标准准入和 VIP 准入并存。
			passPolicy = policy.Code
			break
		}
		if denyPolicy == "" {
			denyPolicy = policy.Code
			denyReason = failureCode
			if denyReason == "" {
				denyReason = "ELIGIBILITY_REJECTED"
			}
		}
	}

	result := eligibilityDecisionPassed
	reason := ""
	policyNo := ""
	if passPolicy != "" {
		policyNo = passPolicy
	} else if evaluated > 0 && denyPolicy != "" {
		result = eligibilityDecisionRejected
		reason = denyReason
		if len(reason) > 512 {
			reason = reason[:512]
		}
		policyNo = denyPolicy
	}
	if len(policyNo) > 64 {
		policyNo = policyNo[:64]
	}
	// 放行决策走批量异步审计，避免每笔购买等待一次独立事务提交；
	// 拒绝决策同步落库，确保失败原因在返回前已经持久化。
	if result == eligibilityDecisionRejected {
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("eligibility_decision_logs").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"id": gorm.Expr("id")})}).
			Create(map[string]any{
				"decision_no": decisionNo, "scene": scene, "policy_no": policyNo, "user_id": in.UserId,
				"box_id": in.BoxId, "result": result, "matched_rule_id": 0, "reason": reason,
				"created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
			}).Error; err != nil {
			return nil, status.Error(codes.Internal, err.Error())
		}
		return nil, status.Error(codes.Aborted, reason)
	}
	l.svcCtx.Decisions.Enqueue(svc.DecisionLog{
		DecisionNo: decisionNo, Scene: scene, PolicyNo: policyNo,
		UserID: in.UserId, BoxID: in.BoxId, Result: result, Reason: reason, TenantID: int64(tenant),
	})
	return &base.EvaluatePolicyResp{Allowed: true, PolicyNo: policyNo}, nil
}

// evaluateBoundPolicy 按赏池绑定的具体策略版本评估；缺失事实视为拒绝，与 server_v2 一致。
func (l *EvaluatePolicyLogic) evaluateBoundPolicy(tenant uint64, in *base.EvaluatePolicyReq, scene string, sceneNo uint32, decisionNo string, providedFacts map[string]any) (*base.EvaluatePolicyResp, error) {
	record, err := loadEligibilityRecord(l.ctx, l.svcCtx, tenant, uint64(in.PolicyId), uint64(in.PolicyVersion))
	if err != nil || record == nil || record.Policy == nil || record.PolicyVersion == nil {
		return nil, status.Error(codes.FailedPrecondition, "eligibility policy not found")
	}
	version := record.PolicyVersion
	if version.Status != base.PolicyStatus(policyStatusPublished) {
		return nil, status.Error(codes.FailedPrecondition, "eligibility policy is not published")
	}
	if sceneNo != 0 && uint32(version.Scene) != sceneNo {
		return nil, status.Error(codes.FailedPrecondition, "eligibility policy scene mismatch")
	}
	needed := make(map[string]bool)
	for _, key := range version.RequiredFacts {
		needed[key] = true
	}
	facts := loadEligibilityFacts(l.ctx, l.svcCtx, int64(tenant), in.UserId, in.BoxId, scene, needed)
	mergeFacts(facts, providedFacts)
	for _, key := range version.RequiredFacts {
		if _, ok := facts[key]; !ok {
			return l.rejectBoundPolicy(tenant, decisionNo, scene, record.Policy.Code, in, "MISSING_REQUIRED_FACT")
		}
	}
	rules := make([]eligibilityRuleEvalRow, 0, len(version.Rules))
	for _, rule := range version.Rules {
		rules = append(rules, eligibilityRuleEvalRow{
			RuleID: rule.RuleId, Expression: rule.Expression, FailureCode: rule.FailureCode,
		})
	}
	passed, failureCode, evalErr := evalPolicyRules(uint32(version.Combination), rules, facts)
	if evalErr != nil {
		return nil, status.Error(codes.FailedPrecondition, evalErr.Error())
	}
	if !passed {
		if failureCode == "" {
			failureCode = "ELIGIBILITY_REJECTED"
		}
		return l.rejectBoundPolicy(tenant, decisionNo, scene, record.Policy.Code, in, failureCode)
	}
	policyNo := record.Policy.Code
	if len(policyNo) > 64 {
		policyNo = policyNo[:64]
	}
	l.svcCtx.Decisions.Enqueue(svc.DecisionLog{
		DecisionNo: decisionNo, Scene: scene, PolicyNo: policyNo,
		UserID: in.UserId, BoxID: in.BoxId, Result: eligibilityDecisionPassed, TenantID: int64(tenant),
	})
	return &base.EvaluatePolicyResp{Allowed: true, PolicyNo: policyNo}, nil
}

func (l *EvaluatePolicyLogic) rejectBoundPolicy(tenant uint64, decisionNo, scene, policyNo string, in *base.EvaluatePolicyReq, reason string) (*base.EvaluatePolicyResp, error) {
	if len(policyNo) > 64 {
		policyNo = policyNo[:64]
	}
	if len(reason) > 512 {
		reason = reason[:512]
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("eligibility_decision_logs").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"id": gorm.Expr("id")})}).
		Create(map[string]any{
			"decision_no": decisionNo, "scene": scene, "policy_no": policyNo, "user_id": in.UserId,
			"box_id": in.BoxId, "result": eligibilityDecisionRejected, "matched_rule_id": 0,
			"reason": reason, "created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
		}).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return nil, status.Error(codes.Aborted, reason)
}

func factValueMap(in map[string]*base.FactValue) map[string]any {
	out := make(map[string]any, len(in))
	for key, fact := range in {
		if fact == nil || fact.Value == nil {
			continue
		}
		switch value := fact.Value.(type) {
		case *base.FactValue_IntValue:
			out[key] = value.IntValue
		case *base.FactValue_StringValue:
			out[key] = value.StringValue
		case *base.FactValue_BoolValue:
			out[key] = value.BoolValue
		case *base.FactValue_StringList:
			if value.StringList != nil {
				out[key] = append([]string(nil), value.StringList.Values...)
			}
		}
	}
	return out
}

func mergeFacts(dst, src map[string]any) {
	for key, value := range src {
		dst[key] = value
	}
}

func evalPolicyRules(combination uint32, rules []eligibilityRuleEvalRow, facts map[string]any) (bool, string, error) {
	if len(rules) == 0 {
		return true, "", nil
	}
	if combination == 2 { // ANY
		firstFailure := ""
		for _, rule := range rules {
			ok, err := evalEligibilityExpression(rule.Expression, facts)
			if err != nil {
				return false, "", err
			}
			if ok {
				return true, "", nil
			}
			if firstFailure == "" {
				firstFailure = rule.FailureCode
			}
		}
		return false, firstFailure, nil
	}
	// 默认 ALL
	for _, rule := range rules {
		ok, err := evalEligibilityExpression(rule.Expression, facts)
		if err != nil {
			return false, "", err
		}
		if !ok {
			return false, rule.FailureCode, nil
		}
	}
	return true, "", nil
}
