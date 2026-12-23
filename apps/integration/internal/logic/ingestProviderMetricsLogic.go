package logic

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"time"

	integrationpb "lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"
	"gorm.io/gorm"
)

type IngestProviderMetricsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIngestProviderMetricsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IngestProviderMetricsLogic {
	return &IngestProviderMetricsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func boundedMetricCode(s string, max int) bool {
	return len(s) > 0 && len(s) <= max && s == strings.TrimSpace(s) && !strings.ContainsAny(s, "\x00\n\r\t")
}

func metricCurrencyCode(s string) bool {
	if len(s) != 3 {
		return false
	}
	for _, r := range s {
		if r < 'A' || r > 'Z' {
			return false
		}
	}
	return true
}

type normalizedMetricSample struct {
	providerMetricCode string
	standardMetric     integrationpb.StandardMetric
	externalObjectID   string
	bucketStart        time.Time
	bucketSeconds      uint32
	dimensionKey       string
	value              int64
	currency           string
	sourceRevision     uint64
}

func validateMetricIngestRequest(in *integrationpb.IngestProviderMetricsReq) ([]normalizedMetricSample, error) {
	if in == nil {
		return nil, errors.New("metric request is required")
	}
	if in.TenantId <= 0 || !boundedMetricCode(in.RequestId, 64) || !boundedMetricCode(in.IdempotencyKey, 128) ||
		!boundedMetricCode(in.ProviderCode, 64) || !boundedMetricCode(in.ExternalAccountId, 128) {
		return nil, errors.New("metric request identity is invalid")
	}
	if len(in.Samples) == 0 || len(in.Samples) > 200 {
		return nil, errors.New("metric sample count must be 1..200")
	}
	type slot struct {
		object    string
		metric    integrationpb.StandardMetric
		start     int64
		seconds   uint32
		dimension string
	}
	seen := make(map[slot]bool, len(in.Samples))
	out := make([]normalizedMetricSample, 0, len(in.Samples))
	for i, s := range in.Samples {
		if s == nil || !boundedMetricCode(s.ProviderMetricCode, 128) ||
			!boundedMetricCode(s.ExternalObjectId, 128) || !boundedMetricCode(s.DimensionKey, 256) {
			return nil, fmt.Errorf("metric sample %d identifier is invalid", i)
		}
		if s.BucketStart == nil || s.BucketStart.CheckValid() != nil || s.SourceRevision == 0 {
			return nil, fmt.Errorf("metric sample %d timestamp or revision is invalid", i)
		}
		if s.BucketSeconds != 3600 && s.BucketSeconds != 86400 {
			return nil, fmt.Errorf("metric sample %d bucket size is invalid", i)
		}
		at := s.BucketStart.AsTime().UTC()
		if at.Nanosecond() != 0 || at.Unix()%int64(s.BucketSeconds) != 0 {
			return nil, fmt.Errorf("metric sample %d bucket start is not UTC-aligned", i)
		}
		if s.Value < 0 {
			return nil, fmt.Errorf("metric sample %d value is negative", i)
		}
		switch s.StandardMetric {
		case integrationpb.StandardMetric_STANDARD_METRIC_IMPRESSIONS,
			integrationpb.StandardMetric_STANDARD_METRIC_CLICKS,
			integrationpb.StandardMetric_STANDARD_METRIC_CONVERSIONS:
			if s.Currency != "" {
				return nil, fmt.Errorf("metric sample %d count currency must be empty", i)
			}
		case integrationpb.StandardMetric_STANDARD_METRIC_SPEND,
			integrationpb.StandardMetric_STANDARD_METRIC_REVENUE:
			if !metricCurrencyCode(s.Currency) {
				return nil, fmt.Errorf("metric sample %d currency is invalid", i)
			}
		default:
			return nil, fmt.Errorf("metric sample %d standard metric is invalid", i)
		}
		key := slot{s.ExternalObjectId, s.StandardMetric, at.Unix(), s.BucketSeconds, s.DimensionKey}
		if seen[key] {
			return nil, fmt.Errorf("metric sample %d repeats a normalized slot", i)
		}
		seen[key] = true
		out = append(out, normalizedMetricSample{
			providerMetricCode: s.ProviderMetricCode, standardMetric: s.StandardMetric,
			externalObjectID: s.ExternalObjectId, bucketStart: at,
			bucketSeconds: s.BucketSeconds, dimensionKey: s.DimensionKey,
			value: s.Value, currency: s.Currency, sourceRevision: s.SourceRevision,
		})
	}
	return out, nil
}

type metricBatchRow struct {
	ID             uint64 `gorm:"column:id"`
	TenantID       uint64 `gorm:"column:tenant_id"`
	RequestID      string `gorm:"column:request_id"`
	IdempotencyKey string `gorm:"column:idempotency_key"`
	RequestHash    []byte `gorm:"column:request_hash"`
	ProviderCode   string `gorm:"column:provider_code"`
	AcceptedCount  uint32 `gorm:"column:accepted_count"`
	StaleCount     uint32 `gorm:"column:stale_count"`
}

func lookupMetricBatch(tx *gorm.DB, ctx context.Context, tenant uint64, provider, requestID, idempotencyKey string) (*metricBatchRow, error) {
	var row metricBatchRow
	res := tx.WithContext(ctx).Raw(`SELECT id, tenant_id, request_id, idempotency_key, request_hash,
		provider_code, accepted_count, stale_count
		FROM integration_metric_batch WHERE tenant_id=? AND request_id=? LIMIT 1`,
		tenant, requestID).Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if row.ID != 0 {
		return &row, nil
	}
	row = metricBatchRow{}
	res = tx.WithContext(ctx).Raw(`SELECT id, tenant_id, request_id, idempotency_key, request_hash,
		provider_code, accepted_count, stale_count
		FROM integration_metric_batch WHERE tenant_id=? AND provider_code=? AND idempotency_key=? LIMIT 1`,
		tenant, provider, idempotencyKey).Scan(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if row.ID == 0 {
		return nil, nil
	}
	return &row, nil
}

func validateReplayBatch(row *metricBatchRow, in *integrationpb.IngestProviderMetricsReq, hash [32]byte) error {
	if row == nil {
		return nil
	}
	if row.TenantID != uint64(in.TenantId) || row.RequestID != in.RequestId ||
		row.IdempotencyKey != in.IdempotencyKey || row.ProviderCode != in.ProviderCode ||
		!bytes.Equal(row.RequestHash, hash[:]) {
		return status.Error(codes.AlreadyExists, "metric ingestion idempotency conflict")
	}
	return nil
}

func (l *IngestProviderMetricsLogic) IngestProviderMetrics(in *integrationpb.IngestProviderMetricsReq) (*integrationpb.IngestProviderMetricsResp, error) {
	samples, err := validateMetricIngestRequest(in)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	wire, err := proto.MarshalOptions{Deterministic: true}.Marshal(in)
	if err != nil {
		return nil, status.Error(codes.Internal, "marshal metric request: "+err.Error())
	}
	requestHash := sha256.Sum256(wire)
	var reply *integrationpb.IngestProviderMetricsResp
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		existing, err := lookupMetricBatch(tx, l.ctx, uint64(in.TenantId), in.ProviderCode, in.RequestId, in.IdempotencyKey)
		if err != nil {
			return err
		}
		if existing != nil {
			if err := validateReplayBatch(existing, in, requestHash); err != nil {
				return err
			}
			reply = &integrationpb.IngestProviderMetricsResp{
				BatchId: existing.ID, AcceptedCount: existing.AcceptedCount,
				StaleCount: existing.StaleCount, Replayed: true,
			}
			return nil
		}
		now := time.Now().UTC()
		if err := tx.Exec(`INSERT INTO integration_metric_batch
			(tenant_id, request_id, idempotency_key, request_hash, provider_code, external_account_id,
			 accepted_count, stale_count, created_at)
			VALUES (?, ?, ?, ?, ?, ?, 0, 0, ?)`,
			in.TenantId, in.RequestId, in.IdempotencyKey, requestHash[:],
			in.ProviderCode, in.ExternalAccountId, now).Error; err != nil {
			return err
		}
		batchID, err := lastInsertID(tx)
		if err != nil || batchID == 0 {
			return fmt.Errorf("resolve metric batch id: %w", err)
		}
		accepted, stale := uint32(0), uint32(0)
		for idx, sample := range samples {
			var current struct {
				SourceRevision uint64 `gorm:"column:source_revision"`
			}
			curRes := tx.Raw(`SELECT source_revision FROM integration_metric_current
				WHERE tenant_id=? AND provider_code=? AND external_account_id=? AND external_object_id=?
				  AND standard_metric=? AND bucket_start=? AND bucket_seconds=? AND dimension_key=?
				LIMIT 1 FOR UPDATE`,
				in.TenantId, in.ProviderCode, in.ExternalAccountId, sample.externalObjectID,
				int32(sample.standardMetric), sample.bucketStart, sample.bucketSeconds, sample.dimensionKey).Scan(&current)
			if curRes.Error != nil {
				return curRes.Error
			}
			isStale := curRes.RowsAffected > 0 && current.SourceRevision >= sample.sourceRevision
			if err := tx.Exec(`INSERT INTO integration_metric_raw
				(tenant_id, batch_id, provider_code, external_account_id, external_object_id,
				 provider_metric_code, standard_metric, bucket_start, bucket_seconds, dimension_key,
				 value, currency, source_revision, is_stale, created_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
				in.TenantId, batchID, in.ProviderCode, in.ExternalAccountId, sample.externalObjectID,
				sample.providerMetricCode, int32(sample.standardMetric), sample.bucketStart,
				sample.bucketSeconds, sample.dimensionKey, sample.value, sample.currency,
				sample.sourceRevision, boolToTinyInt(isStale), now).Error; err != nil {
				return err
			}
			rawID, err := lastInsertID(tx)
			if err != nil || rawID == 0 {
				return fmt.Errorf("resolve metric raw id %d: %w", idx, err)
			}
			if isStale {
				stale++
				continue
			}
			if err := tx.Exec(`INSERT INTO integration_metric_current
				(tenant_id, provider_code, external_account_id, external_object_id, standard_metric,
				 bucket_start, bucket_seconds, dimension_key, value, currency, source_revision, raw_id, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
				ON DUPLICATE KEY UPDATE
				  value=VALUES(value), currency=VALUES(currency), source_revision=VALUES(source_revision),
				  raw_id=VALUES(raw_id), updated_at=VALUES(updated_at)`,
				in.TenantId, in.ProviderCode, in.ExternalAccountId, sample.externalObjectID,
				int32(sample.standardMetric), sample.bucketStart, sample.bucketSeconds,
				sample.dimensionKey, sample.value, sample.currency, sample.sourceRevision,
				rawID, now).Error; err != nil {
				return err
			}
			aggregateID, err := metricAggregateID(uint64(in.TenantId), in.ProviderCode,
				in.ExternalAccountId, sample)
			if err != nil {
				return err
			}
			if err := tx.Exec(`INSERT INTO integration_metric_outbox
				(aggregate_id, event_type, payload, status, attempts, available_at, created_at, tenant_id)
				VALUES (?, ?, ?, 1, 0, ?, ?, ?)`,
				aggregateID, "integration.metric.snapshot.changed.v1", []byte{}, now, now, in.TenantId).Error; err != nil {
				return err
			}
			outboxID, err := lastInsertID(tx)
			if err != nil || outboxID == 0 {
				return fmt.Errorf("resolve metric outbox id: %w", err)
			}
			event := &integrationpb.MetricSnapshotChanged{
				EventId: uint64(outboxID), RawId: uint64(rawID), BatchId: uint64(batchID),
				ProviderCode: in.ProviderCode, ExternalAccountId: in.ExternalAccountId,
				ExternalObjectId: sample.externalObjectID, StandardMetric: sample.standardMetric,
				BucketStart: timestamppb.New(sample.bucketStart), BucketSeconds: sample.bucketSeconds,
				DimensionKey: sample.dimensionKey, Value: sample.value, Currency: sample.currency,
				SourceRevision: sample.sourceRevision, OccurredAt: timestamppb.New(now), TenantId: in.TenantId,
			}
			payload, err := proto.Marshal(event)
			if err != nil {
				return fmt.Errorf("marshal metric snapshot event: %w", err)
			}
			if err := tx.Exec(`UPDATE integration_metric_outbox SET payload=? WHERE id=?`, payload, outboxID).Error; err != nil {
				return err
			}
			accepted++
		}
		if err := tx.Exec(`UPDATE integration_metric_batch SET accepted_count=?, stale_count=? WHERE id=?`,
			accepted, stale, batchID).Error; err != nil {
			return err
		}
		reply = &integrationpb.IngestProviderMetricsResp{
			BatchId: uint64(batchID), AcceptedCount: accepted, StaleCount: stale, Replayed: false,
		}
		return nil
	})
	if err != nil {
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, status.Error(codes.Internal, "ingest provider metrics: "+err.Error())
	}
	if reply == nil {
		return &integrationpb.IngestProviderMetricsResp{}, nil
	}
	return reply, nil
}

func lastInsertID(tx *gorm.DB) (int64, error) {
	var id int64
	if err := tx.Raw(`SELECT LAST_INSERT_ID()`).Scan(&id).Error; err != nil {
		return 0, err
	}
	return id, nil
}

func boolToTinyInt(value bool) int {
	if value {
		return 1
	}
	return 0
}

func metricAggregateID(tenant uint64, provider, externalAccount string, sample normalizedMetricSample) (string, error) {
	key, err := json.Marshal([]any{
		tenant, provider, externalAccount, sample.externalObjectID, int32(sample.standardMetric),
		sample.bucketStart.Unix(), sample.bucketSeconds, sample.dimensionKey,
	})
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(key)
	return hex.EncodeToString(sum[:]), nil
}
