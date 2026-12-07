package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/pkg/utils/userctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
	userID, _ := userctx.FromContext(l.ctx)
	allowed, err := evaluatePoolBindings(l.ctx, l.svcCtx, userID, resp.Pool.Id, "VIEW", gachaEligibilityChecks(resp.Pool.EligibilityBindings))
	if err != nil {
		return nil, err
	}
	if !allowed {
		if userID <= 0 {
			return nil, status.Error(codes.Unauthenticated, "user session required")
		}
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	return toPoolDetail(resp.Pool), nil
}
