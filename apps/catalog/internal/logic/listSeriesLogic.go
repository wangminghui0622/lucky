package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListSeriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListSeriesLogic {
	return &ListSeriesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 系列列表（分页 + 名称搜索 + 品牌筛选）
func (l *ListSeriesLogic) ListSeries(in *catalog.ListSeriesRequest) (*catalog.ListSeriesReply, error) {
	// todo: add your logic here and delete this line

	return &catalog.ListSeriesReply{}, nil
}
