package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateSeriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateSeriesLogic {
	return &UpdateSeriesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 编辑系列名称/品牌/排序权重
func (l *UpdateSeriesLogic) UpdateSeries(in *catalog.UpdateSeriesRequest) (*catalog.Series, error) {
	// todo: add your logic here and delete this line

	return &catalog.Series{}, nil
}
