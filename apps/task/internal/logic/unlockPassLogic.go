package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UnlockPassLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUnlockPassLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UnlockPassLogic {
	return &UnlockPassLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UnlockPassLogic) UnlockPass(in *task.UnlockPassReq) (*task.UnlockPassResp, error) {
	tenant := taskTenant(l.ctx)
	if in.UserId <= 0 || in.PassId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "userId/passId required")
	}
	payload, err := loadPublishedTaskPlan(l.ctx, l.svcCtx, tenant)
	if err != nil {
		return nil, err
	}
	if findPass(payload, uint64(in.PassId)) == nil {
		return nil, status.Error(codes.NotFound, "pass not found")
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO task_pass_progress
		(user_id, pass_id, xp, premium, updated_at, tenant_id)
		VALUES (?, ?, 0, ?, NOW(), ?)
		ON DUPLICATE KEY UPDATE premium=?, updated_at=NOW()`,
		in.UserId, in.PassId, taskPassPremiumUnlocked, tenant, taskPassPremiumUnlocked).Error; err != nil {
		return nil, err
	}
	return &task.UnlockPassResp{}, nil
}
