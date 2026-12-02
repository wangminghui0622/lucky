package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetTaskPlanLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetTaskPlanLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetTaskPlanLogic {
	return &GetTaskPlanLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetTaskPlanLogic) GetTaskPlan(in *ops.GetTaskPlanRequest) (*ops.TaskPlan, error) {
	tenant := authzTenant(l.ctx)
	version := in.Version
	if version == 0 {
		var head struct {
			LatestVersion uint64 `gorm:"column:latest_version"`
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Raw(
			`SELECT latest_version FROM task_plan_head WHERE singleton_id=1`).Scan(&head).Error; err != nil {
			return nil, err
		}
		version = head.LatestVersion
	}
	if version == 0 {
		return &ops.TaskPlan{}, nil
	}
	row, err := loadTaskPlanRow(l.ctx, l.svcCtx, tenant, version)
	if err != nil {
		return nil, err
	}
	if row == nil {
		return nil, status.Error(codes.NotFound, "task plan not found")
	}
	return row.toProto(row.payload()), nil
}
