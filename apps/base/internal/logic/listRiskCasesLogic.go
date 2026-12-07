package logic

import (
	"context"
	"time"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRiskCasesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRiskCasesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRiskCasesLogic {
	return &ListRiskCasesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListRiskCasesLogic) ListRiskCases(in *base.ListRiskCasesRequest) (*base.ListRiskCasesReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = riskTenant(l.ctx)
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	query := l.svcCtx.DB.WithContext(l.ctx).Table("risk_cases").
		Select("id, case_no, decision_id, scene, user_id, risk_score, action, status, assigned_actor_id, created_at").
		Where("tenant_id = ?", tenant)
	if in.ActorId > 0 {
		query = query.Where("assigned_actor_id = ?", in.ActorId)
	}
	if in.Status != base.RiskCaseStatus_RISK_CASE_STATUS_UNSPECIFIED {
		query = query.Where("status = ?", uint32(in.Status))
	}
	if in.BeforeCreatedAtUnixMillis > 0 {
		cursor := time.UnixMilli(in.BeforeCreatedAtUnixMillis)
		query = query.Where("(created_at < ? OR (created_at = ? AND case_no < ?))", cursor, cursor, in.BeforeCaseId)
	}
	var rows []riskCaseRow
	if err := query.Order("created_at DESC, case_no DESC").Limit(pageSize + 1).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &base.ListRiskCasesReply{Cases: make([]*base.RiskCaseSummary, 0, len(rows))}
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		last := rows[len(rows)-1]
		out.NextBeforeCreatedAtUnixMillis = last.CreatedAt.UnixMilli()
		out.NextBeforeCaseId = last.CaseNo
	}
	for i := range rows {
		out.Cases = append(out.Cases, riskCaseRowToSummary(&rows[i]))
	}
	return out, nil
}
