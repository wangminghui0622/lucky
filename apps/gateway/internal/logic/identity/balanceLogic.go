package identity

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BalanceLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 余额查询
func NewBalanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BalanceLogic {
	return &BalanceLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *BalanceLogic) Balance() (*types.BalanceResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	balance, err := walletBalance(l.ctx, l.svcCtx, userID)
	if err != nil {
		return nil, err
	}
	return &types.BalanceResp{BalanceFen: balance}, nil
}
