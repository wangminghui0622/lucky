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
	res := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT result, policy_no, reason
		FROM eligibility_decision_logs WHERE tenant_id=? AND decision_no=?`, tenant, decisionNo).Scan(&existing)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected > 0 {
		if existing.Result == eligibilityDecisionRejected {
			return nil, status.Error(codes.Aborted, existing.Reason)
		}
		return &base.EvaluatePolicyResp{Allowed: true, PolicyNo: existing.PolicyNo}, nil
	}

	var policies []eligibilityPolicyEvalRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT p.id, p.policy_code, p.name, v.version, v.combination, v.required_facts
		FROM eligibility_policies p
		JOIN eligibility_policy_versions v
		  ON v.tenant_id=p.tenant_id AND v.policy_id=p.id AND v.version=p.current_version
		WHERE p.tenant_id=? AND v.status=? AND v.scene=?
		ORDER BY p.id`, tenant, policyStatusPublished, sceneNo).Scan(&policies).Error; err != nil {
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
		if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT rule_id, expression, failure_code
			FROM eligibility_policy_rules
			WHERE tenant_id=? AND policy_id=? AND policy_version=?
			ORDER BY sort_order`, tenant, policy.ID, policy.Version).Scan(&rules).Error; err != nil {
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
		if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO eligibility_decision_logs
			(decision_no, scene, policy_no, user_id, box_id, result, matched_rule_id, reason, created_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, 0, ?, NOW(), ?)
			ON DUPLICATE KEY UPDATE id=id`,
			decisionNo, scene, policyNo, in.UserId, in.BoxId, result, reason, tenant).Error; err != nil {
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
