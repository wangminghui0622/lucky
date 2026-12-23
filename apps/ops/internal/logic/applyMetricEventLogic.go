package logic

import (
	"context"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ApplyMetricEventLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewApplyMetricEventLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ApplyMetricEventLogic {
	return &ApplyMetricEventLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ApplyMetricEventLogic) ApplyMetricEvent(in *ops.ApplyMetricEventRequest) (*ops.ApplyMetricEventReply, error) {
	if in == nil || in.EventId == 0 || in.TenantId == 0 || in.BucketStart == nil ||
		in.BucketSeconds == 0 || in.StandardMetric < ops.StandardMetric_STANDARD_METRIC_IMPRESSIONS ||
		in.StandardMetric > ops.StandardMetric_STANDARD_METRIC_REVENUE {
		return nil, status.Error(codes.InvalidArgument, "invalid metric event")
	}
	providerCode := strings.TrimSpace(in.ProviderCode)
	externalAccountID := strings.TrimSpace(in.ExternalAccountId)
	externalObjectID := strings.TrimSpace(in.ExternalObjectId)
	dimensionKey := strings.TrimSpace(in.DimensionKey)
	currency := strings.ToUpper(strings.TrimSpace(in.Currency))
	if providerCode == "" || len(providerCode) > 64 || len(externalAccountID) > 128 ||
		len(externalObjectID) > 128 || len(dimensionKey) > 256 || len(currency) > 3 {
		return nil, status.Error(codes.InvalidArgument, "invalid metric event dimensions")
	}
	bucketStart := in.BucketStart.AsTime().UTC()
	now := time.Now().UTC()
	applied := false
	err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		inbox := tx.Exec(`INSERT IGNORE INTO reporting_metric_inbox
			(event_id, tenant_id, event_type, source_revision, received_at)
			VALUES (?, ?, ?, ?, ?)`,
			in.EventId, in.TenantId, "integration.metric.snapshot.changed.v1", in.SourceRevision, now)
		if inbox.Error != nil {
			return inbox.Error
		}
		if inbox.RowsAffected == 0 {
			return nil
		}
		var existing struct {
			SourceRevision uint64 `gorm:"column:source_revision"`
		}
		res := tx.Raw(`SELECT source_revision FROM reporting_metric_snapshot
			WHERE tenant_id=? AND provider_code=? AND external_account_id=? AND external_object_id=?
			  AND standard_metric=? AND bucket_start=? AND bucket_seconds=? AND dimension_key=?
			LIMIT 1 FOR UPDATE`,
			in.TenantId, providerCode, externalAccountID, externalObjectID,
			int32(in.StandardMetric), bucketStart, in.BucketSeconds, dimensionKey).Scan(&existing)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected > 0 && existing.SourceRevision > in.SourceRevision {
			return nil
		}
		if err := tx.Exec(`INSERT INTO reporting_metric_snapshot
			(tenant_id, provider_code, external_account_id, external_object_id, standard_metric,
			 bucket_start, bucket_seconds, dimension_key, value, currency, source_revision, event_id, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
			  value=VALUES(value), currency=VALUES(currency), source_revision=VALUES(source_revision),
			  event_id=VALUES(event_id), updated_at=VALUES(updated_at)`,
			in.TenantId, providerCode, externalAccountID, externalObjectID, int32(in.StandardMetric),
			bucketStart, in.BucketSeconds, dimensionKey, in.Value, currency,
			in.SourceRevision, in.EventId, now).Error; err != nil {
			return err
		}
		applied = true
		return nil
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &ops.ApplyMetricEventReply{Applied: applied}, nil
}
