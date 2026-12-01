package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListAdminProductsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminProductsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminProductsLogic {
	return &ListAdminProductsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// 商品管理列表（搜索 品牌/系列/IP/销售类型 价格区间 + 分页）
func (l *ListAdminProductsLogic) ListAdminProducts(in *catalog.ListAdminProductsRequest) (*catalog.ListAdminProductsReply, error) {
	page, pageSize := normalizePage(in.Page, in.PageSize)
	rows, total, err := l.svcCtx.Store.ListAdminProducts(l.ctx, currentTenant(l.ctx), store.AdminProductFilter{
		Keyword:       in.Keyword,
		BrandID:       in.BrandId,
		SeriesID:      in.SeriesId,
		IPID:          in.IpId,
		SaleType:      in.SaleType,
		MinPriceMinor: in.MinPriceMinor,
		MaxPriceMinor: in.MaxPriceMinor,
		SortBy:        in.SortBy,
		SortOrder:     in.SortOrder,
		Status:        int32(in.Status),
		Page:          page,
		PageSize:      pageSize,
	})
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &catalog.ListAdminProductsReply{Total: uint64(total), Page: page, PageSize: pageSize}
	for i := range rows {
		reply.Products = append(reply.Products, adminProductToProto(&rows[i]))
	}
	return reply, nil
}

func normalizePage(page, pageSize uint32) (uint32, uint32) {
	if page == 0 {
		page = 1
	}
	if pageSize == 0 {
		pageSize = 15
	}
	if pageSize > 100 {
		pageSize = 100
	}
	return page, pageSize
}
