package match

import (
	"context"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	matchpb "lucky/apps/gacha/match"
	"lucky/pkg/utils/pagination"
)

type MatchLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewMatchLogic(ctx context.Context, svcCtx *svc.ServiceContext) *MatchLogic {
	return &MatchLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func toAdminPrize(prize *matchpb.Prize) types.AdminMatchPrize {
	if prize == nil {
		return types.AdminMatchPrize{}
	}
	return types.AdminMatchPrize{
		PrizeIndex:       prize.PrizeIndex,
		TotalPairCount:   prize.TotalPairCount,
		Quantity:         prize.Quantity,
		Remaining:        prize.Remaining,
		Name:             prize.Name,
		Grade:            prize.Grade,
		PrizeKind:        int32(prize.PrizeKind),
		CashFen:          prize.CashFen,
		PointsAmount:     prize.PointsAmount,
		CouponTemplateNo: prize.CouponTemplateNo,
		SkuId:            prize.SkuId,
		ImageUrl:         prize.ImageUrl,
	}
}

func toAdminPool(pool *matchpb.Pool) types.AdminMatchPool {
	item := types.AdminMatchPool{
		PoolId:            pool.Id,
		Name:              pool.Name,
		Status:            int32(pool.Status),
		PriceFen:          pool.PriceFen,
		RoundsPerPurchase: pool.RoundsPerPurchase,
		MaxPairCount:      pool.MaxPairCount,
		ConfigJson:        pool.ConfigJson,
		Version:           pool.Version,
		PublishedAt:       pool.PublishedAt,
		CreatedAt:         pool.CreatedAt,
		UpdatedAt:         pool.UpdatedAt,
		Prizes:            []types.AdminMatchPrize{},
	}
	for _, prize := range pool.Prizes {
		item.Prizes = append(item.Prizes, toAdminPrize(prize))
	}
	return item
}

func toPrizes(prizes []types.AdminMatchPrize) []*matchpb.Prize {
	out := make([]*matchpb.Prize, 0, len(prizes))
	for _, prize := range prizes {
		out = append(out, &matchpb.Prize{
			PrizeIndex:       prize.PrizeIndex,
			TotalPairCount:   prize.TotalPairCount,
			Quantity:         prize.Quantity,
			Remaining:        prize.Remaining,
			Name:             prize.Name,
			Grade:            prize.Grade,
			PrizeKind:        matchpb.PrizeKind(prize.PrizeKind),
			CashFen:          prize.CashFen,
			PointsAmount:     prize.PointsAmount,
			CouponTemplateNo: prize.CouponTemplateNo,
			SkuId:            prize.SkuId,
			ImageUrl:         prize.ImageUrl,
		})
	}
	return out
}

func (l *MatchLogic) ListPools(req *types.ListAdminMatchPoolsReq) (*types.ListAdminMatchPoolsResp, error) {
	_, pageSize := pagination.NormalizeInt(1, int(req.PageSize), 100)
	resp, err := l.svcCtx.MatchRpc.ListAdminPools(l.ctx, &matchpb.ListAdminPoolsRequest{
		PageSize:  int32(pageSize),
		PageToken: req.PageToken,
		Status:    matchpb.PoolStatus(req.Status),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListAdminMatchPoolsResp{Items: []types.AdminMatchPool{}, NextPageToken: resp.NextPageToken}
	for _, pool := range resp.Pools {
		out.Items = append(out.Items, toAdminPool(pool))
	}
	return out, nil
}

func (l *MatchLogic) GetPool(poolID int64) (*types.AdminMatchPool, error) {
	resp, err := l.svcCtx.MatchRpc.GetPool(l.ctx, &matchpb.GetPoolRequest{PoolId: poolID})
	if err != nil {
		return nil, err
	}
	item := toAdminPool(resp.Pool)
	return &item, nil
}

func (l *MatchLogic) CreatePool(req *types.CreateMatchPoolReq) (*types.AdminMatchPool, error) {
	requestID := req.RequestId
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.MatchRpc.CreatePool(l.ctx, &matchpb.CreatePoolRequest{
		RequestId:         requestID,
		Name:              req.Name,
		PriceFen:          req.PriceFen,
		RoundsPerPurchase: req.RoundsPerPurchase,
		MaxPairCount:      req.MaxPairCount,
		ConfigJson:        req.ConfigJson,
		Prizes:            toPrizes(req.Prizes),
	})
	if err != nil {
		return nil, err
	}
	item := toAdminPool(resp.Pool)
	return &item, nil
}

func (l *MatchLogic) UpdatePool(req *types.UpdateMatchPoolReq) (*types.AdminMatchPool, error) {
	requestID := req.RequestId
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.MatchRpc.UpdatePool(l.ctx, &matchpb.UpdatePoolRequest{
		PoolId:            req.PoolId,
		RequestId:         requestID,
		Name:              req.Name,
		PriceFen:          req.PriceFen,
		RoundsPerPurchase: req.RoundsPerPurchase,
		MaxPairCount:      req.MaxPairCount,
		ConfigJson:        req.ConfigJson,
		Prizes:            toPrizes(req.Prizes),
	})
	if err != nil {
		return nil, err
	}
	item := toAdminPool(resp.Pool)
	return &item, nil
}

func (l *MatchLogic) PublishPool(poolID int64) (*types.AdminMatchPool, error) {
	resp, err := l.svcCtx.MatchRpc.PublishPool(l.ctx, &matchpb.PoolKeyRequest{PoolId: poolID, RequestId: uuid.NewString()})
	if err != nil {
		return nil, err
	}
	item := toAdminPool(resp.Pool)
	return &item, nil
}

func (l *MatchLogic) OfflinePool(poolID int64) (*types.AdminMatchPool, error) {
	resp, err := l.svcCtx.MatchRpc.OfflinePool(l.ctx, &matchpb.PoolKeyRequest{PoolId: poolID, RequestId: uuid.NewString()})
	if err != nil {
		return nil, err
	}
	item := toAdminPool(resp.Pool)
	return &item, nil
}
