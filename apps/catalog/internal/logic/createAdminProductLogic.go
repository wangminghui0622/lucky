package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateAdminProductLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateAdminProductLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateAdminProductLogic {
	return &CreateAdminProductLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 创建商品（后台商品页；含 IP/品牌/系列/成本/封面字段）
func (l *CreateAdminProductLogic) CreateAdminProduct(in *catalog.CreateAdminProductRequest) (*catalog.AdminProduct, error) {
	// todo: add your logic here and delete this line

	return &catalog.AdminProduct{}, nil
}
