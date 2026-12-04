package logic

import (
	"context"
	"encoding/json"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type CreatePolicyRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePolicyRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePolicyRevisionLogic {
	return &CreatePolicyRevisionLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreatePolicyRevisionLogic) CreatePolicyRevision(in *base.CreatePolicyRevisionRequest) (*base.EligibilityPolicyRecord, error) {
	tenant := eligibilityTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	facts, _ := json.Marshal(in.RequiredFacts)
	hash := eligibilityHash(uint32(in.Scene), uint32(in.Combination), in.Rules, in.RequiredFacts)
	var version uint64
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var head struct {
			LatestVersion uint64 `gorm:"column:latest_version"`
		}
		if err := tx.Raw(`SELECT latest_version FROM eligibility_policies
			WHERE tenant_id=? AND id=? FOR UPDATE`, tenant, in.PolicyId).Scan(&head).Error; err != nil {
			return err
		}
		latest := head.LatestVersion
		if latest == 0 {
			return status.Error(codes.NotFound, "policy not found")
		}
		if latest != in.ExpectedLatestVersion {
			return status.Error(codes.Aborted, "latest version conflict")
		}
		version = latest + 1
		if err := tx.Exec(`INSERT INTO eligibility_policy_versions
			(policy_id, version, scene, status, combination, required_facts, config_hash, created_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), ?)`,
			in.PolicyId, version, in.Scene, policyStatusDraft, in.Combination, string(facts), hash, tenant).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE eligibility_policies SET name=?, latest_version=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, in.Name, version, tenant, in.PolicyId).Error; err != nil {
			return err
		}
		return insertEligibilityRules(tx, tenant, in.PolicyId, version, in.Rules)
	})
	if err != nil {
		return nil, err
	}
	return loadEligibilityRecord(l.ctx, l.svcCtx, tenant, in.PolicyId, version)
}
