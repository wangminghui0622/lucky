package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CopyAdminProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCopyAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CopyAdminProductLogic {
	return &CopyAdminProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 复制商品
func (l *CopyAdminProductLogic) CopyAdminProduct(in *catalog.CopyAdminProductRequest) (*catalog.AdminProduct, error) {
	// todo: add your logic here and delete this line

	return &catalog.AdminProduct{}, nil
}
