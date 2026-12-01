package identity

import (
	"context"
	"fmt"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

type ProfileLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 用户资料（含余额）
func NewProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileLogic {
	return &ProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *ProfileLogic) Profile() (*types.UserProfile, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	profile, err := l.svcCtx.IdentityRpc.GetProfile(l.ctx, &identity.GetProfileReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	balance, err := walletBalance(l.ctx, l.svcCtx, userID)
	if err != nil {
		return nil, err
	}
	return &types.UserProfile{
		UserId:       profile.UserId,
		PublicUserId: profile.PublicUserId,
		Username:     profile.Username,
		Nickname:     profile.Nickname,
		BalanceFen:   balance,
		Balance:      fmt.Sprintf("%.2f", float64(balance)/100),
	}, nil
}
