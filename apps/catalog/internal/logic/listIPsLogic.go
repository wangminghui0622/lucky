package logic

import (
	"context"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListIPsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListIPsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListIPsLogic {
	return &ListIPsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// IP 列表（分页 + 名称搜索，按排序权重倒序）
func (l *ListIPsLogic) ListIPs(in *catalog.ListIPsRequest) (*catalog.ListIPsReply, error) {
	// todo: add your logic here and delete this line

	return &catalog.ListIPsReply{}, nil
}
