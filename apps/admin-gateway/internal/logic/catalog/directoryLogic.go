package catalog

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	catalogpb "lucky/apps/catalog/catalog"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListIpsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListIpsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListIpsLogic {
	return &ListIpsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListIpsLogic) ListIps(req *types.CatalogListReq) (*types.CatalogIpListResp, error) {
	page, size := pageParams(req.PageReq)
	resp, err := l.svcCtx.CatalogRpc.ListIPs(l.ctx, &catalogpb.ListIPsRequest{
		Keyword: req.Keyword, Page: uint32(page), PageSize: uint32(size),
	})
	if err != nil {
		return nil, err
	}
	out := &types.CatalogIpListResp{Total: resp.Total, Page: resp.Page, PageSize: resp.PageSize}
	for _, item := range resp.Ips {
		out.Ips = append(out.Ips, types.CatalogIp{IpId: item.IpId, Name: item.Name, SortWeight: item.SortWeight})
	}
	return out, nil
}

type CreateIpLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateIpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateIpLogic {
	return &CreateIpLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateIpLogic) CreateIp(req *types.CreateCatalogIpReq) (*types.CatalogIp, error) {
	resp, err := l.svcCtx.CatalogRpc.CreateIP(l.ctx, &catalogpb.CreateIPRequest{Name: req.Name, SortWeight: req.SortWeight})
	if err != nil {
		return nil, err
	}
	return &types.CatalogIp{IpId: resp.IpId, Name: resp.Name, SortWeight: resp.SortWeight}, nil
}

type UpdateIpLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateIpLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateIpLogic {
	return &UpdateIpLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateIpLogic) UpdateIp(req *types.UpdateCatalogIpReq) (*types.CatalogIp, error) {
	resp, err := l.svcCtx.CatalogRpc.UpdateIP(l.ctx, &catalogpb.UpdateIPRequest{
		IpId: req.IpId, Name: req.Name, SortWeight: req.SortWeight,
	})
	if err != nil {
		return nil, err
	}
	return &types.CatalogIp{IpId: resp.IpId, Name: resp.Name, SortWeight: resp.SortWeight}, nil
}

type ListBrandsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListBrandsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBrandsLogic {
	return &ListBrandsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListBrandsLogic) ListBrands(req *types.CatalogListReq) (*types.CatalogBrandListResp, error) {
	page, size := pageParams(req.PageReq)
	resp, err := l.svcCtx.CatalogRpc.ListBrands(l.ctx, &catalogpb.ListBrandsRequest{
		Keyword: req.Keyword, Page: uint32(page), PageSize: uint32(size),
	})
	if err != nil {
		return nil, err
	}
	out := &types.CatalogBrandListResp{Total: resp.Total, Page: resp.Page, PageSize: resp.PageSize}
	for _, item := range resp.Brands {
		out.Brands = append(out.Brands, types.CatalogBrand{BrandId: item.BrandId, Name: item.Name, Logo: item.Logo})
	}
	return out, nil
}

type CreateBrandLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateBrandLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBrandLogic {
	return &CreateBrandLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateBrandLogic) CreateBrand(req *types.CreateCatalogBrandReq) (*types.CatalogBrand, error) {
	resp, err := l.svcCtx.CatalogRpc.CreateBrand(l.ctx, &catalogpb.CreateBrandRequest{Name: req.Name, Logo: req.Logo})
	if err != nil {
		return nil, err
	}
	return &types.CatalogBrand{BrandId: resp.BrandId, Name: resp.Name, Logo: resp.Logo}, nil
}

type UpdateBrandLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateBrandLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateBrandLogic {
	return &UpdateBrandLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateBrandLogic) UpdateBrand(req *types.UpdateCatalogBrandReq) (*types.CatalogBrand, error) {
	resp, err := l.svcCtx.CatalogRpc.UpdateBrand(l.ctx, &catalogpb.UpdateBrandRequest{
		BrandId: req.BrandId, Name: req.Name, Logo: req.Logo,
	})
	if err != nil {
		return nil, err
	}
	return &types.CatalogBrand{BrandId: resp.BrandId, Name: resp.Name, Logo: resp.Logo}, nil
}

type ListSeriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListSeriesLogic {
	return &ListSeriesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListSeriesLogic) ListSeries(req *types.CatalogListReq) (*types.CatalogSeriesListResp, error) {
	page, size := pageParams(req.PageReq)
	resp, err := l.svcCtx.CatalogRpc.ListSeries(l.ctx, &catalogpb.ListSeriesRequest{
		Keyword: req.Keyword, BrandId: req.BrandId, Page: uint32(page), PageSize: uint32(size),
	})
	if err != nil {
		return nil, err
	}
	out := &types.CatalogSeriesListResp{Total: resp.Total, Page: resp.Page, PageSize: resp.PageSize}
	for _, item := range resp.Series {
		out.Series = append(out.Series, types.CatalogSeries{
			SeriesId: item.SeriesId, Name: item.Name, BrandId: item.BrandId, BrandName: item.BrandName, SortWeight: item.SortWeight,
		})
	}
	return out, nil
}

type CreateSeriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreateSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateSeriesLogic {
	return &CreateSeriesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreateSeriesLogic) CreateSeries(req *types.CreateCatalogSeriesReq) (*types.CatalogSeries, error) {
	resp, err := l.svcCtx.CatalogRpc.CreateSeries(l.ctx, &catalogpb.CreateSeriesRequest{
		Name: req.Name, BrandId: req.BrandId, SortWeight: req.SortWeight,
	})
	if err != nil {
		return nil, err
	}
	return &types.CatalogSeries{
		SeriesId: resp.SeriesId, Name: resp.Name, BrandId: resp.BrandId, BrandName: resp.BrandName, SortWeight: resp.SortWeight,
	}, nil
}

type UpdateSeriesLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewUpdateSeriesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateSeriesLogic {
	return &UpdateSeriesLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *UpdateSeriesLogic) UpdateSeries(req *types.UpdateCatalogSeriesReq) (*types.CatalogSeries, error) {
	resp, err := l.svcCtx.CatalogRpc.UpdateSeries(l.ctx, &catalogpb.UpdateSeriesRequest{
		SeriesId: req.SeriesId, Name: req.Name, BrandId: req.BrandId, SortWeight: req.SortWeight,
	})
	if err != nil {
		return nil, err
	}
	return &types.CatalogSeries{
		SeriesId: resp.SeriesId, Name: resp.Name, BrandId: resp.BrandId, BrandName: resp.BrandName, SortWeight: resp.SortWeight,
	}, nil
}

func pageParams(req types.PageReq) (int, int) {
	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.PageSize
	if size <= 0 {
		size = 15
	}
	if size > 100 {
		size = 100
	}
	return page, size
}
