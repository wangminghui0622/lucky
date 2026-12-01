package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAdminPoolsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminPoolsLogic {
	return &ListAdminPoolsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListAdminPoolsLogic) ListAdminPools(in *gacha.ListAdminPoolsRequest) (*gacha.ListAdminPoolsResponse, error) {
	// todo: add your logic here and delete this line

	return &gacha.ListAdminPoolsResponse{}, nil
}
