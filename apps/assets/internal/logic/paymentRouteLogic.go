package logic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type paymentRoutePolicyRow struct {
	ID                      int64     `gorm:"column:id"`
	TenantID                int64     `gorm:"column:tenant_id"`
	Channel                 int32     `gorm:"column:channel"`
	Scene                   int32     `gorm:"column:scene"`
	Mode                    int32     `gorm:"column:mode"`
	PinnedProvider          int32     `gorm:"column:pinned_provider"`
	PinnedMerchantAccountID string    `gorm:"column:pinned_merchant_account_id"`
	Version                 int64     `gorm:"column:version"`
	UpdatedBy               int64     `gorm:"column:updated_by"`
	CreatedAt               time.Time `gorm:"column:created_at"`
	UpdatedAt               time.Time `gorm:"column:updated_at"`
}

type paymentRouteCandidateRow struct {
	ID                int64  `gorm:"column:id"`
	PolicyID          int64  `gorm:"column:policy_id"`
	Provider          int32  `gorm:"column:provider"`
	MerchantAccountID string `gorm:"column:merchant_account_id"`
	Priority          int32  `gorm:"column:priority"`
	Weight            int32  `gorm:"column:weight"`
	Enabled           int64  `gorm:"column:enabled"`
}

func validPaymentRouteScope(channel, scene int32) bool {
	return (channel == 1 || channel == 2) && (scene >= 1 && scene <= 3)
}

func paymentRoutePolicyToProto(row *paymentRoutePolicyRow) *assets.PaymentRoutePolicy {
	if row == nil {
		return nil
	}
	return &assets.PaymentRoutePolicy{
		PolicyId: row.ID, TenantId: row.TenantID, Channel: row.Channel, Scene: row.Scene,
		Mode: row.Mode, PinnedProvider: row.PinnedProvider,
		PinnedMerchantAccountId: row.PinnedMerchantAccountID, Version: row.Version,
	}
}

func paymentRouteCandidatesToProto(rows []paymentRouteCandidateRow) []*assets.PaymentRouteCandidate {
	out := make([]*assets.PaymentRouteCandidate, 0, len(rows))
	for _, row := range rows {
		out = append(out, &assets.PaymentRouteCandidate{
			CandidateId: row.ID, PolicyId: row.PolicyID, Provider: row.Provider,
			MerchantAccountId: row.MerchantAccountID, Priority: row.Priority,
			Weight: row.Weight, Enabled: row.Enabled != 0,
		})
	}
	return out
}

type PaymentRouteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPaymentRouteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PaymentRouteLogic {
	return &PaymentRouteLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *PaymentRouteLogic) Get(in *assets.GetPaymentRoutePolicyRequest) (*assets.GetPaymentRoutePolicyResponse, error) {
	if in.TenantId <= 0 || !validPaymentRouteScope(in.Channel, in.Scene) {
		return nil, status.Error(codes.InvalidArgument, "invalid payment route scope")
	}
	var policy paymentRoutePolicyRow
	res := l.svcCtx.DB.WithContext(l.ctx).Table("payment_route_policy").
		Where("tenant_id = ? AND channel = ? AND scene = ?", in.TenantId, in.Channel, in.Scene).
		Limit(1).Find(&policy)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "payment route policy not found")
	}
	var candidates []paymentRouteCandidateRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("payment_route_candidate").
		Where("policy_id = ?", policy.ID).Order("priority ASC, id ASC").Scan(&candidates).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &assets.GetPaymentRoutePolicyResponse{
		Policy: paymentRoutePolicyToProto(&policy), Candidates: paymentRouteCandidatesToProto(candidates),
	}, nil
}

func (l *PaymentRouteLogic) Put(in *assets.PutPaymentRoutePolicyRequest) (*assets.GetPaymentRoutePolicyResponse, error) {
	if in == nil || in.Policy == nil {
		return nil, status.Error(codes.InvalidArgument, "policy required")
	}
	p := in.Policy
	if p.TenantId <= 0 || !validPaymentRouteScope(p.Channel, p.Scene) {
		return nil, status.Error(codes.InvalidArgument, "invalid payment route scope")
	}
	if p.Mode != 1 && p.Mode != 2 {
		return nil, status.Error(codes.InvalidArgument, "invalid payment route mode")
	}
	if p.Mode == 1 && (p.PinnedProvider != 0 || strings.TrimSpace(p.PinnedMerchantAccountId) != "") {
		return nil, status.Error(codes.InvalidArgument, "auto mode cannot pin provider")
	}
	if p.Mode == 2 && (p.PinnedProvider < 1 || p.PinnedProvider > 3 || strings.TrimSpace(p.PinnedMerchantAccountId) == "") {
		return nil, status.Error(codes.InvalidArgument, "pinned mode requires provider and merchant")
	}
	if len(in.Candidates) == 0 || len(in.Candidates) > 16 {
		return nil, status.Error(codes.InvalidArgument, "candidates are required")
	}
	seen := map[string]bool{}
	enabledCount := 0
	type candidateInput struct {
		provider int32
		merchant string
		priority int32
		weight   int32
		enabled  bool
	}
	candidates := make([]candidateInput, 0, len(in.Candidates))
	for _, c := range in.Candidates {
		if c == nil || c.Provider < 1 || c.Provider > 3 {
			return nil, status.Error(codes.InvalidArgument, "invalid candidate provider")
		}
		merchant := strings.TrimSpace(c.MerchantAccountId)
		if merchant == "" || len(merchant) > 64 || merchant != c.MerchantAccountId {
			return nil, status.Error(codes.InvalidArgument, "invalid merchant account id")
		}
		if c.Weight <= 0 || c.Weight > 10000 {
			return nil, status.Error(codes.InvalidArgument, "invalid candidate weight")
		}
		key := strconv.Itoa(int(c.Provider)) + "|" + merchant
		if seen[key] {
			return nil, status.Error(codes.InvalidArgument, "duplicate candidate")
		}
		seen[key] = true
		if c.Enabled {
			enabledCount++
		}
		candidates = append(candidates, candidateInput{
			provider: c.Provider, merchant: merchant, priority: c.Priority,
			weight: c.Weight, enabled: c.Enabled,
		})
	}
	if enabledCount == 0 {
		return nil, status.Error(codes.InvalidArgument, "at least one enabled candidate is required")
	}

	var policyID int64
	var version int64
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		var old paymentRoutePolicyRow
		res := tx.Table("payment_route_policy").Clauses(clause.Locking{Strength: "UPDATE"}).
			Where("tenant_id = ? AND channel = ? AND scene = ?", p.TenantId, p.Channel, p.Scene).
			Limit(1).Find(&old)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			if in.ExpectedVersion != 0 || p.PolicyId != 0 || p.Version != 0 {
				return status.Error(codes.FailedPrecondition, "payment route version conflict")
			}
			now := time.Now().UTC()
			created := paymentRoutePolicyRow{
				TenantID: p.TenantId, Channel: p.Channel, Scene: p.Scene, Mode: p.Mode,
				PinnedProvider: p.PinnedProvider, PinnedMerchantAccountID: p.PinnedMerchantAccountId,
				Version: 1, UpdatedBy: in.OperatorUserId, CreatedAt: now, UpdatedAt: now,
			}
			if err := tx.Table("payment_route_policy").Create(&created).Error; err != nil {
				return err
			}
			policyID, version = created.ID, 1
		} else {
			if old.ID != p.PolicyId || old.Version != in.ExpectedVersion || p.Version != in.ExpectedVersion {
				return status.Error(codes.FailedPrecondition, "payment route version conflict")
			}
			result := tx.Table("payment_route_policy").
				Where("id = ? AND version = ?", old.ID, old.Version).
				Updates(map[string]any{
					"mode": p.Mode, "pinned_provider": p.PinnedProvider,
					"pinned_merchant_account_id": p.PinnedMerchantAccountId,
					"version":                    gorm.Expr("version + 1"), "updated_by": in.OperatorUserId,
					"updated_at": time.Now().UTC(),
				})
			if result.Error != nil {
				return result.Error
			}
			if result.RowsAffected == 0 {
				return status.Error(codes.FailedPrecondition, "payment route version conflict")
			}
			if err := tx.Table("payment_route_candidate").Where("policy_id = ?", old.ID).Delete(&paymentRouteCandidateRow{}).Error; err != nil {
				return err
			}
			policyID, version = old.ID, old.Version+1
		}
		now := time.Now().UTC()
		for _, c := range candidates {
			enabled := int64(0)
			if c.enabled {
				enabled = 1
			}
			row := paymentRouteCandidateRow{
				PolicyID: policyID, Provider: c.provider, MerchantAccountID: c.merchant,
				Priority: c.priority, Weight: c.weight, Enabled: enabled,
			}
			if err := tx.Table("payment_route_candidate").Create(&row).Error; err != nil {
				return err
			}
			_ = now
		}
		return nil
	})
	if err != nil {
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, status.Error(codes.Internal, err.Error())
	}
	var policy paymentRoutePolicyRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("payment_route_policy").
		Where("id = ?", policyID).Limit(1).Find(&policy).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	_ = version
	var outCandidates []paymentRouteCandidateRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("payment_route_candidate").
		Where("policy_id = ?", policyID).Order("priority ASC, id ASC").Scan(&outCandidates).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &assets.GetPaymentRoutePolicyResponse{
		Policy: paymentRoutePolicyToProto(&policy), Candidates: paymentRouteCandidatesToProto(outCandidates),
	}, nil
}
