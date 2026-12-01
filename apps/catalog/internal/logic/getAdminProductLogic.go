package logic

import (
	"context"
	"errors"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetAdminProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAdminProductLogic {
	return &GetAdminProductLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// 商品管理详情（编辑表单完整字段）
func (l *GetAdminProductLogic) GetAdminProduct(in *catalog.GetAdminProductRequest) (*catalog.AdminProductDetail, error) {
	if in.ProductId == 0 {
		return nil, status.Error(codes.InvalidArgument, "商品 ID 无效")
	}
	row, err := l.svcCtx.Store.GetAdminProduct(l.ctx, currentTenant(l.ctx), in.ProductId)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "商品不存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return adminProductDetailToProto(row), nil
}
