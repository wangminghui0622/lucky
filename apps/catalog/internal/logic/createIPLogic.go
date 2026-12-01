package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreateIPLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateIPLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateIPLogic {
	return &CreateIPLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 创建 IP
func (l *CreateIPLogic) CreateIP(in *catalog.CreateIPRequest) (*catalog.IP, error) {
	// todo: add your logic here and delete this line

	return &catalog.IP{}, nil
}
