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
	query := `SELECT id, case_no, decision_id, scene, user_id, risk_score, action, status,
		assigned_actor_id, created_at FROM risk_cases WHERE tenant_id=?`
	args := []any{tenant}
	if in.ActorId > 0 {
		query += ` AND assigned_actor_id=?`
		args = append(args, in.ActorId)
	}
	if in.Status != base.RiskCaseStatus_RISK_CASE_STATUS_UNSPECIFIED {
		query += ` AND status=?`
		args = append(args, uint32(in.Status))
	}
	if in.BeforeCreatedAtUnixMillis > 0 {
		cursor := time.UnixMilli(in.BeforeCreatedAtUnixMillis)
		query += ` AND (created_at < ? OR (created_at = ? AND case_no < ?))`
		args = append(args, cursor, cursor, in.BeforeCaseId)
	}
	query += ` ORDER BY created_at DESC, case_no DESC LIMIT ?`
	args = append(args, pageSize+1)
	var rows []riskCaseRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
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
