package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetSKULogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetSKULogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetSKULogic {
	return &GetSKULogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetSKULogic) GetSKU(in *catalog.GetSKURequest) (*catalog.SKU, error) {
	// todo: add your logic here and delete this line

	return &catalog.SKU{}, nil
}
