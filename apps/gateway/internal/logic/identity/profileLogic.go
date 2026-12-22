package identity

import (
	"context"
	"strings"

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

func NewProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ProfileLogic {
	return &ProfileLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func profileResp(ctx context.Context, svcCtx *svc.ServiceContext, profile *identity.GetProfileResp) (*types.UserProfile, error) {
	balance, err := walletBalance(ctx, svcCtx, profile.UserId)
	if err != nil {
		return nil, err
	}
	return &types.UserProfile{
		UserId: profile.UserId, PublicUserId: profile.PublicUserId, Username: profile.Username,
		Nickname: profile.Nickname, AvatarUrl: profile.AvatarUrl, BalanceFen: balance,
	}, nil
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
	return profileResp(l.ctx, l.svcCtx, profile)
}

func (l *ProfileLogic) Update(req *types.UpdateProfileReq) (*types.UserProfile, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	profile, err := l.svcCtx.IdentityRpc.UpdateProfile(l.ctx, &identity.UpdateProfileReq{
		UserId: userID, Nickname: strings.TrimSpace(req.Nickname),
	})
	if err != nil {
		return nil, err
	}
	return profileResp(l.ctx, l.svcCtx, profile)
}

func (l *ProfileLogic) UpdateAvatar(avatarURL string) (*types.UserProfile, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	profile, err := l.svcCtx.IdentityRpc.UpdateProfile(l.ctx, &identity.UpdateProfileReq{
		UserId: userID, AvatarUrl: avatarURL,
	})
	if err != nil {
		return nil, err
	}
	return profileResp(l.ctx, l.svcCtx, profile)
}

func (l *ProfileLogic) RefreshToken(token string) (*types.LoginResp, error) {
	resp, err := l.svcCtx.IdentityRpc.RefreshToken(l.ctx, &identity.RefreshTokenReq{Token: token})
	if err != nil {
		return nil, err
	}
	return &types.LoginResp{UserId: resp.UserId, Token: resp.Token, PublicUserId: resp.PublicUserId}, nil
}
