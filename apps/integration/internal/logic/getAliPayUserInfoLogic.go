package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetAliPayUserInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetAliPayUserInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAliPayUserInfoLogic {
	return &GetAliPayUserInfoLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetAliPayUserInfoLogic) GetAliPayUserInfo(in *integration.GetAliPayUserInfoReq) (*integration.GetAliPayUserInfoResp, error) {
	if in == nil {
		return nil, mapAlipayOAuthError(errAlipayOAuthInvalid)
	}
	resp, err := alipayUserInfo(l.ctx, l.svcCtx.Alipay, in.AccessToken)
	if err != nil {
		return nil, mapAlipayOAuthError(err)
	}
	return resp, nil
}
