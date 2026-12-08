package gacha

import (
	"context"
	"strings"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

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
	public := strings.EqualFold(strings.TrimSpace(req.Scope), "public")
	var userID int64
	if !public {
		var err error
		userID, err = currentUser(l.ctx)
		if err != nil {
			return nil, err
		}
	}
	var orders []*gacha.Order
	if req.RequestId != "" && !public {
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
		page, size := normalizePage(req.Page, req.PageSize, 10)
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
	l.fillUserInfo(out.List)
	return out, nil
}

func (l *RecordsLogic) fillUserInfo(items []types.RecordItem) {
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
