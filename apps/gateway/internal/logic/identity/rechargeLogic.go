package identity

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type RechargeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 充值（mock，直接加款）
func NewRechargeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RechargeLogic {
	return &RechargeLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RechargeLogic) Recharge(req *types.RechargeReq) (*types.RechargeResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := uuid.NewString()
	resp, err := l.svcCtx.AssetsRpc.Credit(l.ctx, &assets.CreditRequest{
		RequestId:  requestID,
		UserId:     userID,
		WalletKind: assets.WalletKind_WALLET_KIND_CASH,
		AmountFen:  req.AmountFen,
		BizType:    "mock_recharge",
		BizId:      requestID,
		Remark:     "mock recharge",
	})
	if err != nil {
		return nil, err
	}
	return &types.RechargeResp{BalanceFen: resp.AvailableFen}, nil
}
