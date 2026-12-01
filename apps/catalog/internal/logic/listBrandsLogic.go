package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListBrandsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListBrandsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBrandsLogic {
	return &ListBrandsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 品牌列表（分页 + 名称搜索）
func (l *ListBrandsLogic) ListBrands(in *catalog.ListBrandsRequest) (*catalog.ListBrandsReply, error) {
	// todo: add your logic here and delete this line

	return &catalog.ListBrandsReply{}, nil
}
