package logic

import (
	"bytes"
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type PublishPolicyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishPolicyLogic {
	return &PublishPolicyLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PublishPolicyLogic) PublishPolicy(in *base.PublishPolicyRequest) (*base.EligibilityPolicyRecord, error) {
	tenant := eligibilityTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var row struct {
			ConfigHash []byte `gorm:"column:config_hash"`
		}
		res := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			Table("eligibility_policy_versions").
			Select("config_hash").
			Where("tenant_id = ? AND policy_id = ? AND version = ?", tenant, in.PolicyId, in.Version).
			Limit(1).
			Find(&row)
		if res.Error != nil {
			return res.Error
		}
		hash := row.ConfigHash
		if len(hash) == 0 {
			return status.Error(codes.NotFound, "policy version not found")
		}
		if in.ExpectedConfigHash != nil && !bytes.Equal(hash, in.ExpectedConfigHash) {
			return status.Error(codes.Aborted, "config hash conflict")
		}
		if err := tx.Table("eligibility_policy_versions").
			Where("tenant_id = ? AND policy_id = ? AND status = ?", tenant, in.PolicyId, policyStatusPublished).
			Update("status", policyStatusRetired).Error; err != nil {
			return err
		}
		if err := tx.Table("eligibility_policy_versions").
			Where("tenant_id = ? AND policy_id = ? AND version = ?", tenant, in.PolicyId, in.Version).
			Updates(map[string]any{
				"status": policyStatusPublished, "published_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return err
		}
		return tx.Table("eligibility_policies").
			Where("tenant_id = ? AND id = ?", tenant, in.PolicyId).
			Updates(map[string]any{
				"current_version": in.Version, "updated_at": gorm.Expr("NOW()"),
			}).Error
	})
	if err != nil {
		return nil, err
	}
	return loadEligibilityRecord(l.ctx, l.svcCtx, tenant, in.PolicyId, in.Version)
}
