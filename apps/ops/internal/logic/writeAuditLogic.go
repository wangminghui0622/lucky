package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type WriteAuditLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewWriteAuditLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WriteAuditLogic {
	return &WriteAuditLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 审计（内部：网关异步写）
func (l *WriteAuditLogic) WriteAudit(in *ops.WriteAuditRequest) (*ops.WriteAuditReply, error) {
	// todo: add your logic here and delete this line

	return &ops.WriteAuditReply{}, nil
}
