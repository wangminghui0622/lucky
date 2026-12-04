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
	scene := strings.ToUpper(strings.TrimSpace(in.Scene))

	var existing struct {
		RuleNo string `gorm:"column:rule_no"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT rule_no FROM risk_cases
		WHERE tenant_id=? AND case_no=?`, tenant, caseNo).Scan(&existing)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected > 0 {
		reason := fmt.Sprintf("风控命中：%s", existing.RuleNo)
		return &base.RiskEvaluateResp{Passed: false, CaseNo: caseNo, RuleNo: existing.RuleNo, Reason: reason},
			status.Error(codes.Aborted, reason)
	}

	var rules []riskRuleEvalRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, rule_no, fact_key, op, expected_value, severity
		FROM risk_rules WHERE tenant_id=? AND scene=? AND enabled=? ORDER BY id`,
		tenant, scene, riskRuleEnabled).Scan(&rules).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	facts := map[string]any{
		"amount_fen": in.AmountFen,
		"user_id":    in.UserId,
		"box_id":     in.BoxId,
	}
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
		reason := fmt.Sprintf("风控命中：%s", rule.RuleNo)
		err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
			if err := tx.Exec(`INSERT INTO risk_cases
				(case_no, decision_id, rule_no, scene, user_id, box_id, amount_fen, risk_score, action, status,
				 claimant, assigned_actor_id, resolution_code, resolution, created_at, updated_at, tenant_id)
				VALUES (?, '', ?, ?, ?, ?, ?, ?, ?, ?, '', 0, '', '', NOW(), NOW(), ?)
				ON DUPLICATE KEY UPDATE id=id`,
				caseNo, rule.RuleNo, scene, in.UserId, in.BoxId, in.AmountFen,
				riskScore(rule.Severity), riskDecisionActionChallenge, riskCaseStatusOpen, tenant).Error; err != nil {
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
		return &base.RiskEvaluateResp{Passed: false, CaseNo: caseNo, RuleNo: rule.RuleNo, Reason: reason},
			status.Error(codes.Aborted, reason)
	}
	return &base.RiskEvaluateResp{Passed: true}, nil
}
