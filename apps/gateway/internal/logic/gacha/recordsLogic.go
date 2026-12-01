package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 参与记录
func NewRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecordsLogic {
	return &RecordsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RecordsLogic) Records(req *types.RecordsReq) (*types.RecordListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	var orders []*gacha.Order
	if req.RequestId != "" {
		resp, err := l.svcCtx.GachaRpc.GetOrder(l.ctx, &gacha.GetOrderRequest{RequestId: req.RequestId, UserId: userID})
		if err != nil {
			// 支付/开奖尚未产生记录时按空列表返回，前端继续轮询。
			if status.Code(err) == codes.Unauthenticated || status.Code(err) == codes.PermissionDenied {
				return nil, err
			}
			return &types.RecordListResp{List: []types.RecordItem{}, Total: 0}, nil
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
		resp, err := l.svcCtx.GachaRpc.ListRecords(l.ctx, &gacha.ListRecordsRequest{
			PoolId: req.PoolId, UserId: userID, PageSize: int32(size), PageToken: pageToken(page, size),
		})
		if err != nil {
			return nil, err
		}
		orders = resp.Records
	}
	out := &types.RecordListResp{List: make([]types.RecordItem, 0, len(orders))}
	for _, order := range orders {
		if order != nil {
			out.List = append(out.List, toRecord(order))
		}
	}
	out.Total = int64(len(out.List))
	l.fillPoolNames(out.List)
	return out, nil
}

func (l *RecordsLogic) fillPoolNames(items []types.RecordItem) {
	cache := map[int64]string{}
	for i := range items {
		poolID := items[i].PoolId
		name, ok := cache[poolID]
		if !ok {
			resp, err := l.svcCtx.GachaRpc.GetPool(l.ctx, &gacha.GetPoolRequest{PoolId: poolID})
			if err == nil && resp.Pool != nil {
				name = resp.Pool.Name
			}
			cache[poolID] = name
		}
		items[i].PoolName = name
	}
}
