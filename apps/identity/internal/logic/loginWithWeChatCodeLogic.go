package logic

import (
	"context"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"
	integrationpb "lucky/apps/integration/integration"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type LoginWithWeChatCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginWithWeChatCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginWithWeChatCodeLogic {
	return &LoginWithWeChatCodeLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *LoginWithWeChatCodeLogic) LoginWithWeChatCode(in *identity.LoginWithWeChatCodeReq) (*identity.LoginResp, error) {
	if in == nil || in.TenantId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant_id required")
	}
	code := strings.TrimSpace(in.Code)
	if code == "" {
		return nil, status.Error(codes.InvalidArgument, "wechat code required")
	}
	kind, err := thirdPartyKindFromScene(in.Scene)
	if err != nil {
		return nil, err
	}
	var scene integrationpb.WeChatOAuthScene
	switch in.Scene {
	case identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_APP:
		scene = integrationpb.WeChatOAuthScene_WECHAT_OAUTH_SCENE_APP
	case identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM:
		scene = integrationpb.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid wechat oauth scene")
	}
	exchange, err := l.svcCtx.IntegrationRpc.ExchangeWeChatCode(l.ctx, &integrationpb.ExchangeWeChatCodeReq{
		TenantId: in.TenantId, Scene: scene, Code: code,
	})
	if err != nil {
		return nil, err
	}
	if exchange == nil || strings.TrimSpace(exchange.OpenId) == "" {
		return nil, status.Error(codes.Unavailable, "wechat exchange returned empty openid")
	}
	user, err := wechatLoginUser(l.ctx, l.svcCtx, uint64(in.TenantId), kind, exchange.OpenId, exchange.UnionId)
	if err != nil {
		return nil, err
	}
	token, err := issueToken(l.svcCtx.Config.JwtSecret, user.TenantID, user.ID, user.Username, l.svcCtx.Config.JwtExpire())
	if err != nil {
		return nil, status.Error(codes.Internal, "issue token failed")
	}
	return &identity.LoginResp{UserId: user.ID, Token: token, PublicUserId: user.PublicID.String}, nil
}
