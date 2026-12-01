package logic

import (
	"context"
	"errors"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpdateSeriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateSeriesLogic {
	return &UpdateSeriesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateSeriesLogic) UpdateSeries(in *catalog.UpdateSeriesRequest) (*catalog.Series, error) {
	name := strings.TrimSpace(in.Name)
	if in.SeriesId == 0 || in.BrandId == 0 || name == "" || len([]rune(name)) > 128 {
		return nil, status.Error(codes.InvalidArgument, "系列 ID、名称或品牌无效")
	}
	if in.SortWeight < 0 {
		return nil, status.Error(codes.InvalidArgument, "排序权重不能为负")
	}
	row, err := l.svcCtx.Store.UpdateSeries(l.ctx, currentTenant(l.ctx), in.SeriesId, in.BrandId, name, in.SortWeight)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "系列或品牌不存在")
	}
	if errors.Is(err, store.ErrDuplicate) {
		return nil, status.Error(codes.AlreadyExists, "该品牌下系列名称已存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &catalog.Series{SeriesId: row.ID, Name: row.Name, BrandId: row.BrandID, BrandName: row.BrandName, SortWeight: row.SortWeight}, nil
}
