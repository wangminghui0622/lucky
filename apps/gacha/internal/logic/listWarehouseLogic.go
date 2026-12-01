package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListWarehouseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListWarehouseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListWarehouseLogic {
	return &ListWarehouseLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListWarehouseLogic) ListWarehouse(in *gacha.ListWarehouseRequest) (*gacha.ListWarehouseResponse, error) {
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	limit := pageSize(in.PageSize)
	offset := parseOffset(in.PageToken)
	items, err := l.svcCtx.Store.ListWarehouse(l.ctx, in.UserId, int32(in.ItemType), int32(in.Status), offset, limit)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListWarehouseResponse{}
	for i := range items {
		out.Items = append(out.Items, toWarehouseItem(&items[i]))
	}
	out.NextPageToken = nextToken(offset, limit, len(items))
	return out, nil
}
