package logic

import (
	"context"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListSeriesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListSeriesLogic {
	return &ListSeriesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListSeriesLogic) ListSeries(in *catalog.ListSeriesRequest) (*catalog.ListSeriesReply, error) {
	page := in.Page
	if page == 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize == 0 {
		pageSize = 15
	}
	if pageSize > 100 {
		pageSize = 100
	}
	rows, total, err := l.svcCtx.Store.ListSeries(l.ctx, currentTenant(l.ctx), strings.TrimSpace(in.Keyword), in.BrandId, page, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &catalog.ListSeriesReply{Total: uint64(total), Page: page, PageSize: pageSize}
	for _, row := range rows {
		reply.Series = append(reply.Series, &catalog.Series{
			SeriesId: row.ID, Name: row.Name, BrandId: row.BrandID, BrandName: row.BrandName, SortWeight: row.SortWeight,
		})
	}
	return reply, nil
}
