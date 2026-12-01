package identity

import (
	"context"

	"lucky/apps/assets/assets"
	"lucky/apps/gateway/internal/svc"
	"lucky/pkg/utils/userctx"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

func currentUser(ctx context.Context) (int64, error) {
	userID, ok := userctx.FromContext(ctx)
	if !ok {
		return 0, status.Error(codes.Unauthenticated, "unauthorized")
	}
	return userID, nil
}

func walletBalance(ctx context.Context, svcCtx *svc.ServiceContext, userID int64) (int64, error) {
	resp, err := svcCtx.AssetsRpc.GetWallet(ctx, &assets.GetWalletRequest{
		UserId:     userID,
		WalletKind: assets.WalletKind_WALLET_KIND_CASH,
	})
	if err != nil {
		return 0, err
	}
	if resp.Wallet == nil {
		return 0, nil
	}
	return resp.Wallet.AvailableFen, nil
}
