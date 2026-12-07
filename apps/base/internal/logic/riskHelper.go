package logic

import (
	"context"
	"time"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"gorm.io/gorm"
)

type riskCaseRow struct {
	ID              uint64    `gorm:"column:id"`
	CaseNo          string    `gorm:"column:case_no"`
	DecisionID      string    `gorm:"column:decision_id"`
	Scene           string    `gorm:"column:scene"`
	UserID          uint64    `gorm:"column:user_id"`
	RiskScore       int32     `gorm:"column:risk_score"`
	Action          uint32    `gorm:"column:action"`
	Status          uint32    `gorm:"column:status"`
	AssignedActorID uint64    `gorm:"column:assigned_actor_id"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}

func riskTenant(ctx context.Context) uint64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant)
	}
	return 1
}

func riskTransitionFromEvent(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, operationID string) (*base.RiskCaseTransition, error) {
	var row struct {
		CaseID     string    `gorm:"column:case_id"`
		ToStatus   uint32    `gorm:"column:to_status"`
		ActorID    uint64    `gorm:"column:actor_id"`
		OccurredAt time.Time `gorm:"column:occurred_at"`
	}
	if err := svcCtx.DB.WithContext(ctx).Table("risk_case_events").
		Select("case_id, to_status, actor_id, occurred_at").
		Where("tenant_id = ? AND event_id = ?", tenant, operationID).
		Limit(1).
		Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.CaseID == "" {
		return nil, gorm.ErrRecordNotFound
	}
	return &base.RiskCaseTransition{
		CaseId: row.CaseID, Status: base.RiskCaseStatus(row.ToStatus), ActorId: row.ActorID,
		OccurredAtUnixMillis: row.OccurredAt.UnixMilli(),
	}, nil
}

func riskCaseRowToSummary(row *riskCaseRow) *base.RiskCaseSummary {
	return &base.RiskCaseSummary{
		CaseId: row.CaseNo, DecisionId: row.DecisionID, SceneCode: row.Scene,
		UserId: row.UserID, Action: base.RiskDecisionAction(row.Action),
		RiskScore: row.RiskScore, Status: base.RiskCaseStatus(row.Status),
		AssignedActorId: row.AssignedActorID, CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
	}
}
