package logic

import (
	"context"
	"encoding/json"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type WriteAuditLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewWriteAuditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WriteAuditLogic {
	return &WriteAuditLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *WriteAuditLogic) WriteAudit(in *ops.WriteAuditRequest) (*ops.WriteAuditReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	operationID := truncate(strings.TrimSpace(in.OperationId), 128)
	resource := truncate(strings.TrimSpace(in.Resource), 64)
	action := truncate(strings.TrimSpace(in.Action), 64)
	if operationID == "" {
		operationID = resource + "." + action
	}
	if resource == "" || action == "" {
		return nil, status.Error(codes.InvalidArgument, "resource and action required")
	}
	detail := strings.TrimSpace(in.DetailJson)
	if detail == "" {
		detail = "{}"
	}
	if !json.Valid([]byte(detail)) {
		return nil, status.Error(codes.InvalidArgument, "detail_json must be valid json")
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO ops_audit_logs
		(tenant_id, account_id, operation_id, resource, action, target_id, request_id, detail_json)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)`,
		tenant, in.AccountId, operationID, resource, action,
		truncate(strings.TrimSpace(in.TargetId), 64), truncate(strings.TrimSpace(in.RequestId), 64),
		detail).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &ops.WriteAuditReply{Written: true}, nil
}
