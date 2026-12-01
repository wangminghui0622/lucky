package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListEffectiveGrantsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListEffectiveGrantsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListEffectiveGrantsLogic {
	return &ListEffectiveGrantsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListEffectiveGrantsLogic) ListEffectiveGrants(in *ops.ListEffectiveGrantsRequest) (*ops.ListEffectiveGrantsReply, error) {
	// todo: add your logic here and delete this line

	return &ops.ListEffectiveGrantsReply{}, nil
}
