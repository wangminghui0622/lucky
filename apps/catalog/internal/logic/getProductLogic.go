package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProductLogic {
	return &GetProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 查看商品（ACTIVE 读已发布快照，否则读 live 草稿表）
func (l *GetProductLogic) GetProduct(in *catalog.GetProductRequest) (*catalog.Product, error) {
	// todo: add your logic here and delete this line

	return &catalog.Product{}, nil
}
