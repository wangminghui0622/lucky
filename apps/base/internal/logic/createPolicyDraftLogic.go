package logic

import (
	"context"
	"encoding/json"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
)

type CreatePolicyDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePolicyDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePolicyDraftLogic {
	return &CreatePolicyDraftLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreatePolicyDraftLogic) CreatePolicyDraft(in *base.CreatePolicyDraftRequest) (*base.EligibilityPolicyRecord, error) {
	tenant := eligibilityTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	facts, _ := json.Marshal(in.RequiredFacts)
	hash := eligibilityHash(uint32(in.Scene), uint32(in.Combination), in.Rules, in.RequiredFacts)
	var policyID uint64
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		policy := eligibilityPolicyRow{
			Code: in.Code, Name: in.Name, CurrentVersion: 0, LatestVersion: 1, TenantID: tenant,
		}
		if err := tx.Table("eligibility_policies").Create(&policy).Error; err != nil {
			return err
		}
		policyID = policy.ID
		if err := tx.Table("eligibility_policy_versions").Create(map[string]any{
			"policy_id": policyID, "version": 1, "scene": in.Scene, "status": policyStatusDraft,
			"combination": in.Combination, "required_facts": string(facts), "config_hash": hash,
			"created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
		}).Error; err != nil {
			return err
		}
		return insertEligibilityRules(tx, tenant, policyID, 1, in.Rules)
	})
	if err != nil {
		return nil, err
	}
	return loadEligibilityRecord(l.ctx, l.svcCtx, tenant, policyID, 1)
}
