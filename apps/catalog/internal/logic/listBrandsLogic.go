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

type ListBrandsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListBrandsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBrandsLogic {
	return &ListBrandsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListBrandsLogic) ListBrands(in *catalog.ListBrandsRequest) (*catalog.ListBrandsReply, error) {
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
	rows, total, err := l.svcCtx.Store.ListBrands(l.ctx, currentTenant(l.ctx), strings.TrimSpace(in.Keyword), page, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &catalog.ListBrandsReply{Total: uint64(total), Page: page, PageSize: pageSize}
	for _, row := range rows {
		reply.Brands = append(reply.Brands, &catalog.Brand{BrandId: row.ID, Name: row.Name, Logo: row.Logo})
	}
	return reply, nil
}
