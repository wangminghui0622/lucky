package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type VoidAdminPoolsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVoidAdminPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VoidAdminPoolsLogic {
	return &VoidAdminPoolsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *VoidAdminPoolsLogic) VoidAdminPools(req *types.VoidAdminPoolsReq) (*types.VoidAdminPoolsResp, error) {
	pools := make([]*gachapb.VoidAdminPoolItem, 0, len(req.Pools))
	for _, item := range req.Pools {
		pools = append(pools, &gachapb.VoidAdminPoolItem{PoolId: item.PoolId, Mode: item.Mode})
	}
	reply, err := l.svcCtx.GachaRpc.VoidAdminPools(l.ctx, &gachapb.VoidAdminPoolsRequest{Pools: pools})
	if err != nil {
		return nil, err
	}
	return &types.VoidAdminPoolsResp{Voided: reply.Voided}, nil
}
