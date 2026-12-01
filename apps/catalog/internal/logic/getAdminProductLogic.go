package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAdminProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAdminProductLogic {
	return &GetAdminProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 商品管理详情（编辑表单完整字段）
func (l *GetAdminProductLogic) GetAdminProduct(in *catalog.GetAdminProductRequest) (*catalog.AdminProductDetail, error) {
	// todo: add your logic here and delete this line

	return &catalog.AdminProductDetail{}, nil
}
