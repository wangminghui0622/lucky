package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListLedgersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListLedgersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLedgersLogic {
	return &ListLedgersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListLedgersLogic) ListLedgers(in *assets.ListLedgersRequest) (*assets.ListLedgersResponse, error) {
	// todo: add your logic here and delete this line

	return &assets.ListLedgersResponse{}, nil
}
