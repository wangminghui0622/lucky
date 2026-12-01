package gacha

import (
	"context"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type InfiniteRecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfiniteRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfiniteRecordsLogic {
	return &InfiniteRecordsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InfiniteRecordsLogic) InfiniteRecords(req *types.InfiniteRecordsReq) (*types.InfiniteRecordListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	var orders []*infinitepb.Order
	if req.RequestId != "" {
		resp, err := l.svcCtx.GachaRpc.Infinite().GetOrder(l.ctx, &infinitepb.GetOrderRequest{
			RequestId: req.RequestId, UserId: userID,
		})
		if err != nil {
			if status.Code(err) == codes.Unauthenticated || status.Code(err) == codes.PermissionDenied {
				return nil, err
			}
			return &types.InfiniteRecordListResp{List: []types.InfiniteRecordItem{}}, nil
		}
		if resp.Order != nil {
			orders = append(orders, resp.Order)
		}
	} else {
		page := req.Page
		if page <= 0 {
			page = 1
		}
		size := req.PageSize
		if size <= 0 {
			size = 10
		}
		if size > 100 {
			size = 100
		}
		resp, err := l.svcCtx.GachaRpc.Infinite().ListRecords(l.ctx, &infinitepb.ListRecordsRequest{
			UserId: userID, PoolId: req.PoolId, PageSize: int32(size), PageToken: pageToken(page, size),
		})
		if err != nil {
			return nil, err
		}
		orders = resp.Records
	}
	out := &types.InfiniteRecordListResp{List: make([]types.InfiniteRecordItem, 0, len(orders))}
	for _, order := range orders {
		if order != nil {
			out.List = append(out.List, toInfiniteRecord(order))
		}
	}
	l.fillPoolNames(out.List)
	return out, nil
}

func (l *InfiniteRecordsLogic) fillPoolNames(items []types.InfiniteRecordItem) {
	cache := map[int64]string{}
	for i := range items {
		poolID := items[i].PoolId
		name, ok := cache[poolID]
		if !ok {
			resp, err := l.svcCtx.GachaRpc.Infinite().GetPool(l.ctx, &infinitepb.GetPoolRequest{PoolId: poolID})
			if err == nil && resp.Pool != nil {
				name = resp.Pool.Name
			}
			cache[poolID] = name
		}
		items[i].PoolName = name
	}
}
