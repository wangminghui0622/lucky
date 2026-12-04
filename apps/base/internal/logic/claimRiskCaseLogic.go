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
		res := tx.Exec(`UPDATE risk_cases SET status=?, assigned_actor_id=?, claimant=?, updated_at=?
			WHERE tenant_id=? AND case_no=? AND status=?`,
			riskCaseStatusInReview, in.ActorId, strconv.FormatUint(in.ActorId, 10), now, tenant, in.CaseId, riskCaseStatusOpen)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return status.Error(codes.FailedPrecondition, "risk case is not open")
		}
		return tx.Exec(`INSERT INTO risk_case_events
			(event_id, case_id, event_type, from_status, to_status, actor_id, resolution_code, occurred_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, '', ?, ?)`,
			operationID, in.CaseId, riskCaseEventTypeClaimed, riskCaseStatusOpen, riskCaseStatusInReview,
			in.ActorId, now, tenant).Error
	})
	if err != nil {
		return nil, err
	}
	return &base.RiskCaseTransition{
		CaseId: in.CaseId, Status: base.RiskCaseStatus_RISK_CASE_STATUS_IN_REVIEW,
		ActorId: in.ActorId, OccurredAtUnixMillis: now.UnixMilli(),
	}, nil
}
