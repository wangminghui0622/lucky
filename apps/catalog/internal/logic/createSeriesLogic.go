package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateSeriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateSeriesLogic {
	return &CreateSeriesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 创建系列
func (l *CreateSeriesLogic) CreateSeries(in *catalog.CreateSeriesRequest) (*catalog.Series, error) {
	// todo: add your logic here and delete this line

	return &catalog.Series{}, nil
}
