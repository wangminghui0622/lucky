package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishProductRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishProductRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishProductRevisionLogic {
	return &PublishProductRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 发布修订（版本前进 expected+1；已发布幂等重放）
func (l *PublishProductRevisionLogic) PublishProductRevision(in *catalog.PublishProductRevisionRequest) (*catalog.Product, error) {
	// todo: add your logic here and delete this line

	return &catalog.Product{}, nil
}
