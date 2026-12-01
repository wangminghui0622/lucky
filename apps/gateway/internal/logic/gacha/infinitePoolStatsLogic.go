package gacha

import (
	"context"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfinitePoolStatsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfinitePoolStatsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfinitePoolStatsLogic {
	return &InfinitePoolStatsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InfinitePoolStatsLogic) InfinitePoolStats(req *types.InfinitePoolDetailReq) (*types.InfinitePoolStatsResp, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().GetPoolStats(l.ctx, &infinitepb.PoolStatsRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	out := &types.InfinitePoolStatsResp{
		PoolId: resp.Stats.PoolId, TotalDraws: resp.Stats.TotalDraws,
	}
	for _, group := range resp.Stats.Groups {
		out.Groups = append(out.Groups, types.InfiniteGroupStats{
			GroupCode: group.GroupCode, Name: group.Name,
			DrawsSinceLastHit: group.DrawsSinceLastHit, LastHitAt: group.LastHitAt,
		})
	}
	return out, nil
}
