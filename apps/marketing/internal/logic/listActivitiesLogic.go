package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListActivitiesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListActivitiesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListActivitiesLogic {
	return &ListActivitiesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 活动列表 ──
func (l *ListActivitiesLogic) ListActivities(in *marketing.ListActivitiesRequest) (*marketing.ListActivitiesReply, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListActivitiesReply{}, nil
}
