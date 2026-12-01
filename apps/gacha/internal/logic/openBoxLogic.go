package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type OpenBoxLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOpenBoxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenBoxLogic {
	return &OpenBoxLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *OpenBoxLogic) OpenBox(in *gacha.OpenBoxRequest) (*gacha.OpenBoxResponse, error) {
	if in.RequestId == "" {
		return nil, status.Error(codes.InvalidArgument, "request_id is required")
	}
	box, item, err := l.svcCtx.Store.OpenBox(l.ctx, in.UserId, in.ItemId, in.RequestId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.OpenBoxResponse{Box: toWarehouseItem(box), Item: toWarehouseItem(item)}, nil
}
