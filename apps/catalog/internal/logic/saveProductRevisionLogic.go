package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type SaveProductRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSaveProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SaveProductRevisionLogic {
	return &SaveProductRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 保存修订（改标题/SKU 字段；草稿 blob；同内容幂等）
func (l *SaveProductRevisionLogic) SaveProductRevision(in *catalog.SaveProductRevisionRequest) (*catalog.Product, error) {
	// todo: add your logic here and delete this line

	return &catalog.Product{}, nil
}
