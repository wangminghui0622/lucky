package gacha

import (
	"context"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/pkg/utils/userctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type InfinitePoolDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfinitePoolDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfinitePoolDetailLogic {
	return &InfinitePoolDetailLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InfinitePoolDetailLogic) InfinitePoolDetail(req *types.InfinitePoolDetailReq) (*types.InfinitePoolDetailResp, error) {
	resp, err := l.svcCtx.GachaRpc.Infinite().GetPool(l.ctx, &infinitepb.GetPoolRequest{PoolId: req.PoolId})
	if err != nil {
		return nil, err
	}
	userID, _ := userctx.FromContext(l.ctx)
	allowed, err := evaluatePoolBindings(l.ctx, l.svcCtx, userID, resp.Pool.Id, "VIEW", infiniteEligibilityChecks(resp.Pool.EligibilityBindings))
	if err != nil {
		return nil, err
	}
	if !allowed {
		if userID <= 0 {
			return nil, status.Error(codes.Unauthenticated, "user session required")
		}
		return nil, status.Error(codes.NotFound, "pool not found")
	}
	return toInfinitePoolDetail(resp.Pool), nil
}
