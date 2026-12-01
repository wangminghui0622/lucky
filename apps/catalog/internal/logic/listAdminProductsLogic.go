package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAdminProductsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminProductsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminProductsLogic {
	return &ListAdminProductsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 商品管理列表（搜索/厂商/系列/IP/销售类型/价格区间 + 分页）
func (l *ListAdminProductsLogic) ListAdminProducts(in *catalog.ListAdminProductsRequest) (*catalog.ListAdminProductsReply, error) {
	// todo: add your logic here and delete this line

	return &catalog.ListAdminProductsReply{}, nil
}
