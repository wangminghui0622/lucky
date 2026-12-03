package logic

import (
	"context"
	"database/sql"
	"encoding/json"
	"reflect"
	"strings"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListPoolHistoryLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPoolHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoolHistoryLogic {
	return &ListPoolHistoryLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListPoolHistoryLogic) ListPoolHistory(in *gacha.ListPoolHistoryRequest) (*gacha.ListPoolHistoryResponse, error) {
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil || tenant <= 0 {
		return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	if in.PoolId <= 0 {
		return &gacha.ListPoolHistoryResponse{}, nil
	}
	var rows []struct {
		ID         int64          `gorm:"column:id"`
		Mode       string         `gorm:"column:mode"`
		Action     string         `gorm:"column:action"`
		BeforeJSON sql.NullString `gorm:"column:before_json"`
		AfterJSON  sql.NullString `gorm:"column:after_json"`
		Reason     string         `gorm:"column:reason"`
		OperatorID int64          `gorm:"column:operator_id"`
		CreatedAt  time.Time      `gorm:"column:created_at"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, mode, action, before_json, after_json,
		reason, operator_id, created_at FROM pool_operation_logs
		WHERE tenant_id=? AND pool_id=? ORDER BY id DESC LIMIT 200`, tenant, in.PoolId).Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取赏池记录失败")
	}
	out := &gacha.ListPoolHistoryResponse{Items: make([]*gacha.PoolHistoryItem, 0, len(rows))}
	for _, row := range rows {
		beforeJSON, afterJSON := diffHistorySnapshots(row.BeforeJSON.String, row.AfterJSON.String)
		if row.Action != "CREATE" && beforeJSON == "" && afterJSON == "" {
			continue
		}
		out.Items = append(out.Items, &gacha.PoolHistoryItem{
			Id: row.ID, Mode: row.Mode, Action: row.Action,
			BeforeJson: beforeJSON, AfterJson: afterJSON,
			Reason: row.Reason, OperatorId: row.OperatorID, CreatedAt: row.CreatedAt.Unix(),
		})
	}
	return out, nil
}

// diffHistorySnapshots 只保留发生变化字段的前后值，忽略版本号和自动更新时间等噪音字段。
func diffHistorySnapshots(before, after string) (string, string) {
	before = strings.TrimSpace(before)
	after = strings.TrimSpace(after)
	if before == "" {
		return "", after
	}
	if after == "" {
		return before, ""
	}
	var beforeObj, afterObj map[string]any
	if json.Unmarshal([]byte(before), &beforeObj) != nil || json.Unmarshal([]byte(after), &afterObj) != nil {
		return before, after
	}
	ignore := func(key string) bool {
		return key == "version" || key == "updated_at"
	}
	changedBefore := make(map[string]any)
	changedAfter := make(map[string]any)
	for key, oldValue := range beforeObj {
		if ignore(key) {
			continue
		}
		newValue, ok := afterObj[key]
		if !ok || !reflect.DeepEqual(oldValue, newValue) {
			changedBefore[key] = oldValue
			if ok {
				changedAfter[key] = newValue
			}
		}
	}
	for key, newValue := range afterObj {
		if ignore(key) {
			continue
		}
		if _, ok := beforeObj[key]; !ok {
			changedAfter[key] = newValue
		}
	}
	if len(changedBefore) == 0 && len(changedAfter) == 0 {
		return "", ""
	}
	beforeBytes, _ := json.Marshal(changedBefore)
	afterBytes, _ := json.Marshal(changedAfter)
	return string(beforeBytes), string(afterBytes)
}
