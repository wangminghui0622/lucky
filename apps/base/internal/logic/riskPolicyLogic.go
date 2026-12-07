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

type PublishRiskPolicyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishRiskPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishRiskPolicyLogic {
	return &PublishRiskPolicyLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PublishRiskPolicyLogic) PublishRiskPolicy(in *base.PublishRiskPolicyRequest) (*base.RiskPolicyVersion, error) {
	tenant := riskTenant(l.ctx)
	policyID := strings.TrimSpace(in.PolicyId)
	sceneCode := strings.ToUpper(strings.TrimSpace(in.SceneCode))
	if policyID == "" || len(policyID) > 64 || in.Version == 0 || sceneCode == "" || len(sceneCode) > 64 {
		return nil, status.Error(codes.InvalidArgument, "policy_id, version and scene_code are required")
	}
	if in.Status != base.RiskPolicyStatus_RISK_POLICY_STATUS_SHADOW &&
		in.Status != base.RiskPolicyStatus_RISK_POLICY_STATUS_CANARY {
		return nil, status.Error(codes.InvalidArgument, "only SHADOW or CANARY policies can be published")
	}
	if len(in.Rules) == 0 {
		return nil, status.Error(codes.InvalidArgument, "risk policy requires at least one rule")
	}
	seen := make(map[string]struct{}, len(in.Rules))
	rules := make([]riskPolicyRuleRow, 0, len(in.Rules))
	for i, rule := range in.Rules {
		if rule == nil {
			return nil, status.Error(codes.InvalidArgument, "risk policy rule is required")
		}
		ruleID := strings.TrimSpace(rule.RuleId)
		featureKey := strings.TrimSpace(rule.FeatureKey)
		reasonCode := strings.TrimSpace(rule.ReasonCode)
		if ruleID == "" || len(ruleID) > 64 || featureKey == "" || len(featureKey) > 64 ||
			reasonCode == "" || len(reasonCode) > 64 || rule.RiskScore < 0 || rule.RiskScore > 100 ||
			rule.Action < base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW ||
			rule.Action > base.RiskDecisionAction_RISK_DECISION_ACTION_DENY {
			return nil, status.Errorf(codes.InvalidArgument, "risk policy rule %d is invalid", i)
		}
		if _, exists := seen[ruleID]; exists {
			return nil, status.Errorf(codes.InvalidArgument, "duplicate risk policy rule %s", ruleID)
		}
		seen[ruleID] = struct{}{}
		sortOrder := rule.SortOrder
		if sortOrder == 0 {
			sortOrder = int32(i)
		}
		rules = append(rules, riskPolicyRuleRow{
			RuleID: ruleID, FeatureKey: strings.ToLower(featureKey), MinimumValue: rule.MinimumValue,
			Action: uint32(rule.Action), RiskScore: rule.RiskScore, ReasonCode: reasonCode, SortOrder: sortOrder,
		})
	}
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var used int64
		if err := tx.Table("risk_decision_logs").
			Where("tenant_id = ? AND policy_id = ? AND policy_version = ?", tenant, policyID, in.Version).
			Count(&used).Error; err != nil {
			return err
		}
		if used > 0 {
			return fmt.Errorf("policy version already used by decisions")
		}
		versionUpdates := clause.Assignments(map[string]any{
			"scene_code":   gorm.Expr("VALUES(scene_code)"),
			"status":       gorm.Expr("VALUES(status)"),
			"published_at": gorm.Expr("NOW()"),
		})
		if err := tx.Table("risk_policy_versions").
			Clauses(clause.OnConflict{DoUpdates: versionUpdates}).
			Create(map[string]any{
				"tenant_id": tenant, "policy_id": policyID, "version": in.Version,
				"scene_code": sceneCode, "status": uint32(in.Status),
				"created_at": gorm.Expr("NOW()"), "published_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
		if err := tx.Table("risk_policy_rules").
			Where("tenant_id = ? AND policy_id = ? AND policy_version = ?", tenant, policyID, in.Version).
			Delete(map[string]any{}).Error; err != nil {
			return err
		}
		for _, rule := range rules {
			if err := tx.Table("risk_policy_rules").Create(map[string]any{
				"tenant_id": tenant, "policy_id": policyID, "policy_version": in.Version,
				"rule_id": rule.RuleID, "feature_key": rule.FeatureKey, "minimum_value": rule.MinimumValue,
				"action": rule.Action, "risk_score": rule.RiskScore, "reason_code": rule.ReasonCode,
				"sort_order": rule.SortOrder,
			}).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, status.Error(codes.FailedPrecondition, err.Error())
	}
	return l.loadPolicy(tenant, policyID, in.Version)
}

func (l *PublishRiskPolicyLogic) loadPolicy(tenant uint64, policyID string, version uint32) (*base.RiskPolicyVersion, error) {
	var row struct {
		PolicyID    string    `gorm:"column:policy_id"`
		Version     uint32    `gorm:"column:version"`
		SceneCode   string    `gorm:"column:scene_code"`
		Status      uint32    `gorm:"column:status"`
		CreatedAt   time.Time `gorm:"column:created_at"`
		PublishedAt time.Time `gorm:"column:published_at"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("risk_policy_versions").
		Select("policy_id, version, scene_code, status, created_at, published_at").
		Where("tenant_id = ? AND policy_id = ? AND version = ?", tenant, policyID, version).
		Limit(1).
		Find(&row)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "risk policy not found")
	}
	var rules []riskPolicyRuleRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("risk_policy_rules").
		Select("rule_id, feature_key, minimum_value, action, risk_score, reason_code, sort_order").
		Where("tenant_id = ? AND policy_id = ? AND policy_version = ?", tenant, policyID, version).
		Order("sort_order, rule_id").
		Scan(&rules).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &base.RiskPolicyVersion{
		PolicyId: row.PolicyID, Version: row.Version, SceneCode: row.SceneCode,
		Status: base.RiskPolicyStatus(row.Status), CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
	}
	if !row.PublishedAt.IsZero() {
		out.PublishedAtUnixMillis = row.PublishedAt.UnixMilli()
	}
	for _, rule := range rules {
		out.Rules = append(out.Rules, &base.RiskPolicyRule{
			RuleId: rule.RuleID, FeatureKey: rule.FeatureKey, MinimumValue: rule.MinimumValue,
			Action: base.RiskDecisionAction(rule.Action), RiskScore: rule.RiskScore,
			ReasonCode: rule.ReasonCode, SortOrder: rule.SortOrder,
		})
	}
	return out, nil
}

type ListRiskPoliciesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRiskPoliciesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskPoliciesLogic {
	return &ListRiskPoliciesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRiskPoliciesLogic) ListRiskPolicies(_ *base.ListRiskPoliciesRequest) (*base.ListRiskPoliciesReply, error) {
	tenant := riskTenant(l.ctx)
	var rows []struct {
		PolicyID string `gorm:"column:policy_id"`
		Version  uint32 `gorm:"column:version"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("risk_policy_versions").
		Select("policy_id, version").
		Where("tenant_id = ?", tenant).
		Order("policy_id, version DESC").
		Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	publisher := NewPublishRiskPolicyLogic(l.ctx, l.svcCtx)
	out := &base.ListRiskPoliciesReply{Policies: make([]*base.RiskPolicyVersion, 0, len(rows))}
	for _, row := range rows {
		policy, err := publisher.loadPolicy(tenant, row.PolicyID, row.Version)
		if err != nil {
			return nil, err
		}
		out.Policies = append(out.Policies, policy)
	}
	return out, nil
}

type SetRiskCanaryConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetRiskCanaryConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRiskCanaryConfigLogic {
	return &SetRiskCanaryConfigLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *SetRiskCanaryConfigLogic) SetRiskCanaryConfig(in *base.SetRiskCanaryConfigRequest) (*base.RiskCanaryConfig, error) {
	tenant := riskTenant(l.ctx)
	scene := strings.ToUpper(strings.TrimSpace(in.SceneCode))
	policyID := strings.TrimSpace(in.PolicyId)
	salt := strings.TrimSpace(in.Salt)
	if scene == "" || len(scene) > 64 || in.PolicyVersion == 0 || in.PercentageBasisPoints > 10000 {
		return nil, status.Error(codes.InvalidArgument, "invalid risk canary config")
	}
	if in.Enabled && (policyID == "" || salt == "") {
		return nil, status.Error(codes.InvalidArgument, "enabled canary requires policy and salt")
	}
	if policyID != "" {
		if err := requireRiskPolicy(l.ctx, l.svcCtx, tenant, policyID, in.PolicyVersion, base.RiskPolicyStatus_RISK_POLICY_STATUS_CANARY); err != nil {
			return nil, err
		}
	}
	canaryUpdates := clause.Assignments(map[string]any{
		"policy_id":               gorm.Expr("VALUES(policy_id)"),
		"policy_version":          gorm.Expr("VALUES(policy_version)"),
		"percentage_basis_points": gorm.Expr("VALUES(percentage_basis_points)"),
		"salt":                    gorm.Expr("VALUES(salt)"),
		"enabled":                 gorm.Expr("VALUES(enabled)"),
		"revision":                gorm.Expr("revision + 1"),
		"updated_at":              gorm.Expr("NOW()"),
	})
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("risk_canary_config").
		Clauses(clause.OnConflict{DoUpdates: canaryUpdates}).
		Create(map[string]any{
			"tenant_id": tenant, "scene_code": scene, "policy_id": policyID,
			"policy_version": in.PolicyVersion, "percentage_basis_points": in.PercentageBasisPoints,
			"salt": salt, "enabled": boolInt(in.Enabled), "revision": 1,
			"updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return l.load(tenant, scene)
}

func (l *SetRiskCanaryConfigLogic) load(tenant uint64, scene string) (*base.RiskCanaryConfig, error) {
	var row struct {
		PolicyID              string    `gorm:"column:policy_id"`
		PolicyVersion         uint32    `gorm:"column:policy_version"`
		PercentageBasisPoints uint32    `gorm:"column:percentage_basis_points"`
		Salt                  string    `gorm:"column:salt"`
		Enabled               int32     `gorm:"column:enabled"`
		Revision              uint64    `gorm:"column:revision"`
		UpdatedAt             time.Time `gorm:"column:updated_at"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("risk_canary_config").
		Select("policy_id, policy_version, percentage_basis_points, salt, enabled, revision, updated_at").
		Where("tenant_id = ? AND scene_code = ?", tenant, scene).
		Limit(1).
		Find(&row)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return &base.RiskCanaryConfig{SceneCode: scene}, nil
	}
	return &base.RiskCanaryConfig{
		SceneCode: scene, PolicyId: row.PolicyID, PolicyVersion: row.PolicyVersion,
		PercentageBasisPoints: row.PercentageBasisPoints, Salt: row.Salt,
		Enabled: row.Enabled == riskRuleEnabled, Revision: row.Revision, UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(),
	}, nil
}

type SetRiskShadowConfigLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetRiskShadowConfigLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetRiskShadowConfigLogic {
	return &SetRiskShadowConfigLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *SetRiskShadowConfigLogic) SetRiskShadowConfig(in *base.SetRiskShadowConfigRequest) (*base.RiskShadowConfig, error) {
	tenant := riskTenant(l.ctx)
	scene := strings.ToUpper(strings.TrimSpace(in.SceneCode))
	policyID := strings.TrimSpace(in.PolicyId)
	if scene == "" || len(scene) > 64 || in.PolicyVersion == 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid risk shadow config")
	}
	if in.Enabled && policyID == "" {
		return nil, status.Error(codes.InvalidArgument, "enabled shadow requires policy")
	}
	if policyID != "" {
		if err := requireRiskPolicy(l.ctx, l.svcCtx, tenant, policyID, in.PolicyVersion, base.RiskPolicyStatus_RISK_POLICY_STATUS_SHADOW); err != nil {
			return nil, err
		}
	}
	shadowUpdates := clause.Assignments(map[string]any{
		"policy_id":      gorm.Expr("VALUES(policy_id)"),
		"policy_version": gorm.Expr("VALUES(policy_version)"),
		"enabled":        gorm.Expr("VALUES(enabled)"),
		"revision":       gorm.Expr("revision + 1"),
		"updated_at":     gorm.Expr("NOW()"),
	})
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("risk_shadow_config").
		Clauses(clause.OnConflict{DoUpdates: shadowUpdates}).
		Create(map[string]any{
			"tenant_id": tenant, "scene_code": scene, "policy_id": policyID,
			"policy_version": in.PolicyVersion, "enabled": boolInt(in.Enabled),
			"revision": 1, "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return l.load(tenant, scene)
}

func (l *SetRiskShadowConfigLogic) load(tenant uint64, scene string) (*base.RiskShadowConfig, error) {
	var row struct {
		PolicyID      string    `gorm:"column:policy_id"`
		PolicyVersion uint32    `gorm:"column:policy_version"`
		Enabled       int32     `gorm:"column:enabled"`
		Revision      uint64    `gorm:"column:revision"`
		UpdatedAt     time.Time `gorm:"column:updated_at"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("risk_shadow_config").
		Select("policy_id, policy_version, enabled, revision, updated_at").
		Where("tenant_id = ? AND scene_code = ?", tenant, scene).
		Limit(1).
		Find(&row)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return &base.RiskShadowConfig{SceneCode: scene}, nil
	}
	return &base.RiskShadowConfig{
		SceneCode: scene, PolicyId: row.PolicyID, PolicyVersion: row.PolicyVersion,
		Enabled: row.Enabled == riskRuleEnabled, Revision: row.Revision, UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(),
	}, nil
}

type GetRiskPolicyConfigsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetRiskPolicyConfigsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetRiskPolicyConfigsLogic {
	return &GetRiskPolicyConfigsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetRiskPolicyConfigsLogic) GetRiskPolicyConfigs(in *base.GetRiskPolicyConfigsRequest) (*base.RiskPolicyConfigsReply, error) {
	tenant := riskTenant(l.ctx)
	scene := strings.ToUpper(strings.TrimSpace(in.SceneCode))
	canary, err := NewSetRiskCanaryConfigLogic(l.ctx, l.svcCtx).load(tenant, scene)
	if err != nil {
		return nil, err
	}
	shadow, err := NewSetRiskShadowConfigLogic(l.ctx, l.svcCtx).load(tenant, scene)
	if err != nil {
		return nil, err
	}
	return &base.RiskPolicyConfigsReply{Canary: canary, Shadow: shadow}, nil
}

type ListRiskDecisionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRiskDecisionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskDecisionsLogic {
	return &ListRiskDecisionsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRiskDecisionsLogic) ListRiskDecisions(in *base.ListRiskDecisionsRequest) (*base.ListRiskDecisionsReply, error) {
	tenant := riskTenant(l.ctx)
	size := int(in.PageSize)
	if size <= 0 {
		size = 20
	}
	if size > 100 {
		size = 100
	}
	q := l.svcCtx.DB.WithContext(l.ctx).Table("risk_decision_logs").
		Select(`id, decision_id, request_id, scene_code, user_id, device_id, action, risk_score,
			reason_codes, policy_id, policy_version, canary_blob, shadow_blob, decided_at`).
		Where("tenant_id = ?", tenant)
	if in.BeforeId > 0 {
		q = q.Where("id < ?", in.BeforeId)
	}
	if scene := strings.ToUpper(strings.TrimSpace(in.SceneCode)); scene != "" {
		q = q.Where("scene_code = ?", scene)
	}
	if in.UserId > 0 {
		q = q.Where("user_id = ?", in.UserId)
	}
	var rows []struct {
		ID            uint64    `gorm:"column:id"`
		DecisionID    string    `gorm:"column:decision_id"`
		RequestID     string    `gorm:"column:request_id"`
		SceneCode     string    `gorm:"column:scene_code"`
		UserID        int64     `gorm:"column:user_id"`
		DeviceID      int64     `gorm:"column:device_id"`
		Action        uint32    `gorm:"column:action"`
		RiskScore     int32     `gorm:"column:risk_score"`
		ReasonCodes   []byte    `gorm:"column:reason_codes"`
		PolicyID      string    `gorm:"column:policy_id"`
		PolicyVersion uint32    `gorm:"column:policy_version"`
		CanaryBlob    []byte    `gorm:"column:canary_blob"`
		ShadowBlob    []byte    `gorm:"column:shadow_blob"`
		DecidedAt     time.Time `gorm:"column:decided_at"`
	}
	if err := q.Order("id DESC").Limit(size).Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	out := &base.ListRiskDecisionsReply{Items: make([]*base.RiskDecisionItem, 0, len(rows))}
	for _, row := range rows {
		var reasons []string
		_ = json.Unmarshal(row.ReasonCodes, &reasons)
		out.Items = append(out.Items, &base.RiskDecisionItem{
			DecisionId: row.DecisionID, RequestId: row.RequestID, SceneCode: row.SceneCode,
			UserId: row.UserID, DeviceId: row.DeviceID, Action: base.RiskDecisionAction(row.Action),
			RiskScore: row.RiskScore, ReasonCodes: reasons, PolicyId: row.PolicyID,
			PolicyVersion: row.PolicyVersion, CanaryJson: string(row.CanaryBlob),
			ShadowJson: string(row.ShadowBlob), DecidedAtUnixMillis: row.DecidedAt.UnixMilli(),
		})
		if len(out.Items) == size {
			out.NextBeforeId = row.ID
		}
	}
	return out, nil
}

func requireRiskPolicy(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, policyID string, version uint32, policyStatus base.RiskPolicyStatus) error {
	var count int64
	if err := svcCtx.DB.WithContext(ctx).Table("risk_policy_versions").
		Where("tenant_id = ? AND policy_id = ? AND version = ? AND status = ? AND published_at IS NOT NULL",
			tenant, policyID, version, uint32(policyStatus)).
		Count(&count).Error; err != nil {
		return status.Error(codes.Internal, err.Error())
	}
	if count == 0 {
		return status.Error(codes.FailedPrecondition, "risk policy is not published with the required status")
	}
	return nil
}

func boolInt(value bool) int32 {
	if value {
		return 1
	}
	return 0
}
