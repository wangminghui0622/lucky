package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type AssignLuckyUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAssignLuckyUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AssignLuckyUserLogic {
	return &AssignLuckyUserLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *AssignLuckyUserLogic) AssignLuckyUser(in *gacha.AssignLuckyUserRequest) (*gacha.AssignLuckyUserReply, error) {
	if in.PoolId <= 0 || in.PrizeIndex <= 0 || in.UserId < 0 {
		return nil, status.Error(codes.InvalidArgument, "pool_id, prize_index and user_id are invalid")
	}
	if err := l.svcCtx.Store.AssignLuckyUser(l.ctx, in.PoolId, in.PrizeIndex, in.UserId); err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.AssignLuckyUserReply{PoolId: in.PoolId, PrizeIndex: in.PrizeIndex, UserId: in.UserId}, nil
}
