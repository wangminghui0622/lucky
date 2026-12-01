package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPublishedProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPublishedProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPublishedProductLogic {
	return &GetPublishedProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 读取已发布快照（任意历史版本）
func (l *GetPublishedProductLogic) GetPublishedProduct(in *catalog.GetPublishedProductRequest) (*catalog.Product, error) {
	// todo: add your logic here and delete this line

	return &catalog.Product{}, nil
}
