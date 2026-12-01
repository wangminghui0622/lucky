package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PoolDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 赏池详情（含奖品公示）
func NewPoolDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PoolDetailLogic {
	return &PoolDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PoolDetailLogic) PoolDetail(req *types.PoolDetailReq) (*types.PoolDetailResp, error) {
	resp, err := l.svcCtx.GachaRpc.GetPool(l.ctx, &gacha.GetPoolRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	return toPoolDetail(resp.Pool), nil
}
