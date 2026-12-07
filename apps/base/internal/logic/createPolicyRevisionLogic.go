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
	"gorm.io/gorm/clause"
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
		res := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("eligibility_policies").
			Select("latest_version").
			Where("tenant_id = ? AND id = ?", tenant, in.PolicyId).
			Limit(1).
			Find(&head)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return status.Error(codes.NotFound, "policy not found")
		}
		latest := head.LatestVersion
		if latest != in.ExpectedLatestVersion {
			return status.Error(codes.Aborted, "latest version conflict")
		}
		version = latest + 1
		if err := tx.Table("eligibility_policy_versions").Create(map[string]any{
			"policy_id": in.PolicyId, "version": version, "scene": in.Scene,
			"status": policyStatusDraft, "combination": in.Combination,
			"required_facts": string(facts), "config_hash": hash,
			"created_at": gorm.Expr("NOW()"), "tenant_id": tenant,
		}).Error; err != nil {
			return err
		}
		if err := tx.Table("eligibility_policies").
			Where("tenant_id = ? AND id = ?", tenant, in.PolicyId).
			Updates(map[string]any{
				"name": in.Name, "latest_version": version, "updated_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
		return insertEligibilityRules(tx, tenant, in.PolicyId, version, in.Rules)
	})
	if err != nil {
		return nil, err
	}
	return loadEligibilityRecord(l.ctx, l.svcCtx, tenant, in.PolicyId, version)
}
