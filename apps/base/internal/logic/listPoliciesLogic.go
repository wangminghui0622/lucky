package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPoliciesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPoliciesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoliciesLogic {
	return &ListPoliciesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListPoliciesLogic) ListPolicies(in *base.ListPoliciesRequest) (*base.ListPoliciesReply, error) {
	tenant := eligibilityTenant(l.ctx)
	if in.TenantId > 0 {
		tenant = in.TenantId
	}
	pageSize := in.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 20
	}
	var rows []eligibilityPolicyRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("eligibility_policies").
		Select("id, tenant_id, policy_code, name, current_version, latest_version, created_at, updated_at").
		Where("tenant_id = ? AND id > ?", tenant, in.AfterPolicyId).
		Order("id").
		Limit(int(pageSize)).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &base.ListPoliciesReply{Policies: make([]*base.EligibilityPolicyRecord, 0, len(rows))}
	for _, row := range rows {
		version := row.CurrentVersion
		if version == 0 {
			version = row.LatestVersion
		}
		record, err := loadEligibilityRecord(l.ctx, l.svcCtx, tenant, row.ID, version)
		if err != nil {
			continue
		}
		out.Policies = append(out.Policies, record)
	}
	if len(rows) == int(pageSize) {
		out.NextAfterPolicyId = rows[len(rows)-1].ID
	}
	return out, nil
}
