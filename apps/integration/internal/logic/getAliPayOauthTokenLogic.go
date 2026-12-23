package logic

import (
	"context"
	"errors"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetAliPayOauthTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetAliPayOauthTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetAliPayOauthTokenLogic {
	return &GetAliPayOauthTokenLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func mapAlipayOAuthError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errAlipayOAuthNotConfigured):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, errAlipayOAuthInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, errAlipayOAuthAPI):
		return status.Error(codes.Unavailable, err.Error())
	default:
		return status.Error(codes.Internal, "alipay oauth: "+err.Error())
	}
}

func (l *GetAliPayOauthTokenLogic) GetAliPayOauthToken(in *integration.GetAliPayOauthTokenReq) (*integration.GetAliPayOauthTokenResp, error) {
	resp, err := alipayExchangeToken(l.ctx, l.svcCtx.Alipay, in)
	if err != nil {
		return nil, mapAlipayOAuthError(err)
	}
	return resp, nil
}
