package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveDashboardLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveDashboardLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveDashboardLogic {
	return &SaveDashboardLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SaveDashboardLogic) SaveDashboard(in *ops.SaveDashboardRequest) (*ops.Dashboard, error) {
	// todo: add your logic here and delete this line

	return &ops.Dashboard{}, nil
}
