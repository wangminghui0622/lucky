package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type AssignLuckyUserLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewAssignLuckyUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AssignLuckyUserLogic {
	return &AssignLuckyUserLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *AssignLuckyUserLogic) AssignLuckyUser(req *types.AssignLuckyUserReq) (*types.AssignLuckyUserResp, error) {
	reply, err := l.svcCtx.GachaRpc.AssignLuckyUser(l.ctx, &gacha.AssignLuckyUserRequest{
		PoolId: req.PoolId, PrizeIndex: req.PrizeIndex, UserId: req.UserId,
	})
	if err != nil {
		return nil, err
	}
	return &types.AssignLuckyUserResp{
		PoolId: reply.PoolId, PrizeIndex: reply.PrizeIndex, UserId: reply.UserId,
	}, nil
}
