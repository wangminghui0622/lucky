package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type RequestPhoneLoginCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRequestPhoneLoginCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RequestPhoneLoginCodeLogic {
	return &RequestPhoneLoginCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 手机号/微信登录（请求形状，响应维持本仓 LoginResp）──
func (l *RequestPhoneLoginCodeLogic) RequestPhoneLoginCode(in *identity.RequestPhoneLoginCodeReq) (*identity.RequestPhoneLoginCodeResp, error) {
	// todo: add your logic here and delete this line

	return &identity.RequestPhoneLoginCodeResp{}, nil
}
