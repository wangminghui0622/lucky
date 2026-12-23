package identity

import (
	"context"
	"strings"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type WeChatLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewWeChatLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *WeChatLoginLogic {
	return &WeChatLoginLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *WeChatLoginLogic) WeChatLogin(req *types.WeChatLoginReq) (*types.LoginResp, error) {
	tenantID := req.TenantId
	if tenantID <= 0 {
		tenantID = 1
	}
	code := strings.TrimSpace(req.Code)
	if code == "" {
		return nil, status.Error(codes.InvalidArgument, "wechat code required")
	}
	scene := req.Scene
	if scene == 0 {
		scene = int32(identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM)
	}
	if scene != int32(identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_APP) &&
		scene != int32(identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM) {
		return nil, status.Error(codes.InvalidArgument, "invalid wechat oauth scene")
	}
	resp, err := l.svcCtx.IdentityRpc.LoginWithWeChatCode(l.ctx, &identity.LoginWithWeChatCodeReq{
		TenantId: tenantID, Code: code,
		Scene: identity.WeChatOAuthScene(scene),
		DeviceId: req.DeviceId, ClientFingerprint: req.ClientFingerprint,
	})
	if err != nil {
		return nil, err
	}
	return &types.LoginResp{UserId: resp.UserId, Token: resp.Token, PublicUserId: resp.PublicUserId}, nil
}
