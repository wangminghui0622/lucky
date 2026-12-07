package logic

import (
	"context"
	"errors"
	"strconv"
	"time"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ClaimRiskCaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewClaimRiskCaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ClaimRiskCaseLogic {
	return &ClaimRiskCaseLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ClaimRiskCaseLogic) ClaimRiskCase(in *base.ClaimRiskCaseRequest) (*base.RiskCaseTransition, error) {
	if in.CaseId == "" || in.ActorId == 0 {
		return nil, status.Error(codes.InvalidArgument, "caseId/actorId required")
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
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		res := tx.Table("risk_cases").
			Where("tenant_id = ? AND case_no = ? AND status = ?", tenant, in.CaseId, riskCaseStatusOpen).
			Updates(map[string]any{
				"status": riskCaseStatusInReview, "assigned_actor_id": in.ActorId,
				"claimant": strconv.FormatUint(in.ActorId, 10), "updated_at": now,
			})
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return status.Error(codes.FailedPrecondition, "risk case is not open")
		}
		return tx.Table("risk_case_events").Create(map[string]any{
			"event_id": operationID, "case_id": in.CaseId, "event_type": riskCaseEventTypeClaimed,
			"from_status": riskCaseStatusOpen, "to_status": riskCaseStatusInReview,
			"actor_id": in.ActorId, "resolution_code": "", "occurred_at": now, "tenant_id": tenant,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	return &base.RiskCaseTransition{
		CaseId: in.CaseId, Status: base.RiskCaseStatus_RISK_CASE_STATUS_IN_REVIEW,
		ActorId: in.ActorId, OccurredAtUnixMillis: now.UnixMilli(),
	}, nil
}
