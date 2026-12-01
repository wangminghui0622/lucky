package logic

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreateAdminProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAdminProductLogic {
	return &CreateAdminProductLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// 创建商品（后台商品页；含 IP/品牌/系列/成本/封面字段）
func (l *CreateAdminProductLogic) CreateAdminProduct(in *catalog.CreateAdminProductRequest) (*catalog.AdminProduct, error) {
	title := strings.TrimSpace(in.Title)
	if title == "" || len([]rune(title)) > 255 {
		return nil, status.Error(codes.InvalidArgument, "商品名称不能为空且不能超过 255 字")
	}
	if in.IpId == 0 || in.BrandId == 0 || in.SeriesId == 0 {
		return nil, status.Error(codes.InvalidArgument, "IP、品牌、系列不能为空")
	}
	if in.CostAmountMinor < 0 || in.SaleAmountMinor < 0 {
		return nil, status.Error(codes.InvalidArgument, "价格不能为负")
	}
	tenant := currentTenant(l.ctx)
	if err := l.svcCtx.Store.ValidateAdminProductRefs(l.ctx, tenant, in.IpId, in.BrandId, in.SeriesId); errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.InvalidArgument, "IP、品牌或系列不存在，或系列不属于所选品牌")
	} else if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	productCode := strings.TrimSpace(in.ProductCode)
	if productCode == "" {
		productCode = generateProductCode()
	} else if len([]rune(productCode)) > 64 {
		return nil, status.Error(codes.InvalidArgument, "商品编码不能超过 64 字")
	}
	saleType := strings.TrimSpace(in.SaleType)
	if saleType == "" {
		saleType = "IN_STOCK"
	}
	extra := store.AdminProductExtra{
		TotalStock:      in.TotalStock,
		FrozenStock:     in.FrozenStock,
		SaleAmountMinor: in.SaleAmountMinor,
		HalfBodyImage:   in.HalfBodyImage,
		ThumbURL:        in.ThumbUrl,
		DetailIntro:     in.DetailIntro,
		DetailImages:    in.DetailImages,
		DetailParams:    adminDetailParams(in.DetailParams),
	}
	row := &store.AdminProductRow{
		ProductCode:     productCode,
		Title:           title,
		Status:          int32(catalog.ProductStatus_PRODUCT_STATUS_DRAFT),
		Version:         1,
		IPID:            in.IpId,
		BrandID:         in.BrandId,
		SeriesID:        in.SeriesId,
		SaleType:        saleType,
		CostAmountMinor: in.CostAmountMinor,
		CoverURL:        strings.TrimSpace(in.CoverUrl),
		AdminJSON:       marshalAdminProductExtra(extra),
		TenantID:        int64(tenant),
	}
	saved, err := l.svcCtx.Store.CreateAdminProduct(l.ctx, row)
	if errors.Is(err, store.ErrDuplicate) {
		return nil, status.Error(codes.AlreadyExists, "商品编码已存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return adminProductToProto(saved), nil
}

func generateProductCode() string {
	return fmt.Sprintf("P%d", time.Now().UnixNano())
}
