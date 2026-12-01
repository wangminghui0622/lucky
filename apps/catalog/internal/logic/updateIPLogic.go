package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdateIPLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateIPLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateIPLogic {
	return &UpdateIPLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 编辑 IP 名称/排序权重
func (l *UpdateIPLogic) UpdateIP(in *catalog.UpdateIPRequest) (*catalog.IP, error) {
	// todo: add your logic here and delete this line

	return &catalog.IP{}, nil
}
