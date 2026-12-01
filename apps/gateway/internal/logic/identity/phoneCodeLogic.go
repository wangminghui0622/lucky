package identity

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

type PhoneCodeLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPhoneCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PhoneCodeLogic {
	return &PhoneCodeLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PhoneCodeLogic) PhoneCode(req *types.PhoneCodeReq) (*types.PhoneCodeResp, error) {
	tenantID := req.TenantId
	if tenantID <= 0 {
		tenantID = 1
	}
	resp, err := l.svcCtx.IdentityRpc.RequestPhoneLoginCode(l.ctx, &identity.RequestPhoneLoginCodeReq{
		TenantId: tenantID, Phone: req.Phone,
	})
	if err != nil {
		return nil, err
	}
	return &types.PhoneCodeResp{ExpiresAtUnix: resp.ExpiresAtUnix}, nil
}
