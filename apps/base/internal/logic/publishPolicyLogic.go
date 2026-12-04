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
		if err := tx.Raw(`SELECT config_hash FROM eligibility_policy_versions
			WHERE tenant_id=? AND policy_id=? AND version=? FOR UPDATE`,
			tenant, in.PolicyId, in.Version).Scan(&row).Error; err != nil {
			return err
		}
		hash := row.ConfigHash
		if len(hash) == 0 {
			return status.Error(codes.NotFound, "policy version not found")
		}
		if in.ExpectedConfigHash != nil && !bytes.Equal(hash, in.ExpectedConfigHash) {
			return status.Error(codes.Aborted, "config hash conflict")
		}
		if err := tx.Exec(`UPDATE eligibility_policy_versions SET status=?
			WHERE tenant_id=? AND policy_id=? AND status=?`,
			policyStatusRetired, tenant, in.PolicyId, policyStatusPublished).Error; err != nil {
			return err
		}
		if err := tx.Exec(`UPDATE eligibility_policy_versions SET status=?, published_at=NOW()
			WHERE tenant_id=? AND policy_id=? AND version=?`,
			policyStatusPublished, tenant, in.PolicyId, in.Version).Error; err != nil {
			return err
		}
		return tx.Exec(`UPDATE eligibility_policies SET current_version=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, in.Version, tenant, in.PolicyId).Error
	})
	if err != nil {
		return nil, err
	}
	return loadEligibilityRecord(l.ctx, l.svcCtx, tenant, in.PolicyId, in.Version)
}
