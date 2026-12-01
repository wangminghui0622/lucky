package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveProductVariantRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveProductVariantRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveProductVariantRevisionLogic {
	return &SaveProductVariantRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 保存变体修订（增删规格值/SKU；稳定 SKU 组合不可变）
func (l *SaveProductVariantRevisionLogic) SaveProductVariantRevision(in *catalog.SaveProductVariantRevisionRequest) (*catalog.Product, error) {
	// todo: add your logic here and delete this line

	return &catalog.Product{}, nil
}
