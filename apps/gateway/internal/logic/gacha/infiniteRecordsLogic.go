package gacha

import (
	"context"
	"strings"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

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
	public := strings.EqualFold(strings.TrimSpace(req.Scope), "public")
	var userID int64
	if !public {
		var err error
		userID, err = currentUser(l.ctx)
		if err != nil {
			return nil, err
		}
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
		page, size := normalizePage(req.Page, req.PageSize, 10)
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
	l.fillUserInfo(out.List)
	if public {
		l.fillDrawNos(out.List)
	}
	return out, nil
}

func (l *InfiniteRecordsLogic) fillUserInfo(items []types.InfiniteRecordItem) {
	cache := map[int64]string{}
	for i := range items {
		userID := items[i].UserId
		if userID <= 0 {
			continue
		}
		nickname, ok := cache[userID]
		if !ok {
			resp, err := l.svcCtx.IdentityRpc.GetProfile(l.ctx, &identity.GetProfileReq{UserId: userID})
			if err == nil && resp != nil {
				nickname = maskNickname(resp.Nickname)
			}
			cache[userID] = nickname
		}
		items[i].UserNickname = nickname
	}
}

func (l *InfiniteRecordsLogic) fillDrawNos(items []types.InfiniteRecordItem) {
	cursors := map[int64]int64{}
	for i := range items {
		poolID := items[i].PoolId
		cursor, ok := cursors[poolID]
		if !ok {
			if resp, err := l.svcCtx.GachaRpc.Infinite().GetPoolStats(l.ctx, &infinitepb.PoolStatsRequest{PoolId: poolID}); err == nil && resp.Stats != nil {
				cursor = resp.Stats.TotalDraws
			}
			cursors[poolID] = cursor
		}
		count := int64(items[i].Count)
		if count < 1 {
			count = 1
		}
		start := cursor - count + 1
		if start < 1 {
			start = 1
		}
		items[i].DrawNo = start
		cursors[poolID] = start - 1
	}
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
