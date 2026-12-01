package identity

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

type PhoneLoginLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPhoneLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PhoneLoginLogic {
	return &PhoneLoginLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PhoneLoginLogic) PhoneLogin(req *types.PhoneLoginReq) (*types.LoginResp, error) {
	tenantID := req.TenantId
	if tenantID <= 0 {
		tenantID = 1
	}
	resp, err := l.svcCtx.IdentityRpc.LoginWithPhoneCode(l.ctx, &identity.LoginWithPhoneCodeReq{
		TenantId: tenantID, Phone: req.Phone, Code: req.Code,
		DeviceId: req.DeviceId, ClientFingerprint: req.ClientFingerprint,
	})
	if err != nil {
		return nil, err
	}
	return &types.LoginResp{UserId: resp.UserId, Token: resp.Token, PublicUserId: resp.PublicUserId}, nil
}
