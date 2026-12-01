package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateAdminProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateAdminProductLogic {
	return &UpdateAdminProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 编辑商品（后台商品页展示字段）
func (l *UpdateAdminProductLogic) UpdateAdminProduct(in *catalog.UpdateAdminProductRequest) (*catalog.AdminProduct, error) {
	// todo: add your logic here and delete this line

	return &catalog.AdminProduct{}, nil
}
