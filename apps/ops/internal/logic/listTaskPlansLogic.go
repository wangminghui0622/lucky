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
	return &ListTaskPlansLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListTaskPlansLogic) ListTaskPlans(in *ops.ListTaskPlansRequest) (*ops.ListTaskPlansReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ListTaskPlansReply{}, nil
}
