package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPoolsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoolsLogic {
	return &ListPoolsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListPoolsLogic) ListPools(in *gacha.ListPoolsRequest) (*gacha.ListPoolsResponse, error) {
	// todo: add your logic here and delete this line

	return &gacha.ListPoolsResponse{}, nil
}
