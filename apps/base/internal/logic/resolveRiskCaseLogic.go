package logic

import (
	"context"
	"errors"
	"time"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ResolveRiskCaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResolveRiskCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveRiskCaseLogic {
	return &ResolveRiskCaseLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ResolveRiskCaseLogic) ResolveRiskCase(in *base.ResolveRiskCaseRequest) (*base.RiskCaseTransition, error) {
	if in.CaseId == "" || in.ActorId == 0 || in.ResolutionCode == "" {
		return nil, status.Error(codes.InvalidArgument, "caseId/actorId/resolutionCode required")
	}
	if in.Status != base.RiskCaseStatus_RISK_CASE_STATUS_RESOLVED &&
		in.Status != base.RiskCaseStatus_RISK_CASE_STATUS_DISMISSED {
		return nil, status.Error(codes.InvalidArgument, "status must be RESOLVED or DISMISSED")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = riskTenant(l.ctx)
	}
	operationID := in.OperationId
	if operationID == "" {
		operationID = uuid.NewString()
	}
	if replay, err := riskTransitionFromEvent(l.ctx, l.svcCtx, tenant, operationID); err == nil {
		return replay, nil
	} else if !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	now := time.Now()
	eventType := riskCaseEventTypeResolved
	if in.Status == base.RiskCaseStatus_RISK_CASE_STATUS_DISMISSED {
		eventType = riskCaseEventTypeDismissed
	}
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Table("risk_cases").
			Where("tenant_id = ? AND case_no = ? AND status = ? AND assigned_actor_id = ?",
				tenant, in.CaseId, riskCaseStatusInReview, in.ActorId).
			Updates(map[string]any{
				"status": uint32(in.Status), "resolution_code": in.ResolutionCode, "updated_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return status.Error(codes.FailedPrecondition, "risk case is not assigned to this actor")
		}
		return tx.Table("risk_case_events").Create(map[string]any{
			"event_id": operationID, "case_id": in.CaseId, "event_type": eventType,
			"from_status": riskCaseStatusInReview, "to_status": uint32(in.Status),
			"actor_id": in.ActorId, "resolution_code": in.ResolutionCode,
			"occurred_at": now, "tenant_id": tenant,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return &base.RiskCaseTransition{
		CaseId: in.CaseId, Status: in.Status, ActorId: in.ActorId, OccurredAtUnixMillis: now.UnixMilli(),
	}, nil
}
