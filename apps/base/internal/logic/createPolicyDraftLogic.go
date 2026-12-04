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
		if err := tx.Exec(`INSERT INTO eligibility_policies
			(policy_code, name, current_version, latest_version, created_at, updated_at, tenant_id)
			VALUES (?, ?, 0, 1, NOW(), NOW(), ?)`, in.Code, in.Name, tenant).Error; err != nil {
			return err
		}
		var inserted struct {
			ID uint64 `gorm:"column:id"`
		}
		if err := tx.Raw(`SELECT LAST_INSERT_ID() AS id`).Scan(&inserted).Error; err != nil {
			return err
		}
		policyID = inserted.ID
		if err := tx.Exec(`INSERT INTO eligibility_policy_versions
			(policy_id, version, scene, status, combination, required_facts, config_hash, created_at, tenant_id)
			VALUES (?, 1, ?, ?, ?, ?, ?, NOW(), ?)`,
			policyID, in.Scene, policyStatusDraft, in.Combination, string(facts), hash, tenant).Error; err != nil {
			return err
		}
		return insertEligibilityRules(tx, tenant, policyID, 1, in.Rules)
	})
	if err != nil {
		return nil, err
	}
	return loadEligibilityRecord(l.ctx, l.svcCtx, tenant, policyID, 1)
}
