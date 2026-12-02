package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListTaskPlansLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListTaskPlansLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListTaskPlansLogic {
	return &ListTaskPlansLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListTaskPlansLogic) ListTaskPlans(in *ops.ListTaskPlansRequest) (*ops.ListTaskPlansReply, error) {
	tenant := authzTenant(l.ctx)
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	query := `SELECT version, status, config_hash, config_blob, created_at, published_at
		FROM task_plan_version WHERE tenant_id=?`
	args := []any{tenant}
	if in.AfterVersion > 0 {
		query += ` AND version < ?`
		args = append(args, in.AfterVersion)
	}
	query += ` ORDER BY version DESC LIMIT ?`
	args = append(args, pageSize+1)
	var rows []taskPlanRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, args...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	reply := &ops.ListTaskPlansReply{}
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		reply.NextAfterVersion = rows[len(rows)-1].Version
	}
	reply.Plans = make([]*ops.TaskPlan, 0, len(rows))
	for i := range rows {
		reply.Plans = append(reply.Plans, rows[i].toProto(rows[i].payload()))
	}
	return reply, nil
}
