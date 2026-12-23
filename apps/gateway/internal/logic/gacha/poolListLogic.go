package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/pkg/utils/userctx"

	"github.com/zeromicro/go-zero/core/logx"
)

type PoolListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 赏池列表
func NewPoolListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PoolListLogic {
	return &PoolListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PoolListLogic) PoolList(req *types.PageReq) (*types.PoolListResp, error) {
	page, size := normalizePage(req.Page, req.PageSize, 20)
	resp, err := l.svcCtx.GachaRpc.ListPools(l.ctx, &gacha.ListPoolsRequest{
		PageSize:  int32(size),
		PageToken: pageToken(page, size),
	})
	if err != nil {
		return nil, err
	}
	userID, _ := userctx.FromContext(l.ctx)
	out := &types.PoolListResp{List: make([]types.PoolItem, 0, len(resp.Pools))}
	for _, pool := range resp.Pools {
		allowed, err := evaluatePoolBindings(l.ctx, l.svcCtx, userID, pool.Id, "DISCOVER", gachaEligibilityChecks(pool.EligibilityBindings))
		if err != nil {
			return nil, err
		}
		if !allowed {
			continue
		}
		out.List = append(out.List, poolItem(pool))
	}
	out.Total = int64(len(out.List))
	return out, nil
}
