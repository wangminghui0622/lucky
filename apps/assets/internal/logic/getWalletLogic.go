package logic

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetWalletLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetWalletLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetWalletLogic {
	return &GetWalletLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetWalletLogic) GetWallet(in *assets.GetWalletRequest) (*assets.WalletResponse, error) {
	w, err := l.svcCtx.Store.GetWallet(l.ctx, in.UserId, int32(in.WalletKind))
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &assets.WalletResponse{Wallet: toWallet(w)}, nil
}
