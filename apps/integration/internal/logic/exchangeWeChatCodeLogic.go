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

type ExchangeWeChatCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewExchangeWeChatCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ExchangeWeChatCodeLogic {
	return &ExchangeWeChatCodeLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func mapWeChatError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errWeChatInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, errWeChatNotConfigured):
		return status.Error(codes.FailedPrecondition, err.Error())
	case errors.Is(err, errWeChatAPI):
		return status.Error(codes.Unavailable, err.Error())
	default:
		return status.Error(codes.Internal, "wechat: "+err.Error())
	}
}

func (l *ExchangeWeChatCodeLogic) ExchangeWeChatCode(in *integration.ExchangeWeChatCodeReq) (*integration.ExchangeWeChatCodeResp, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	openID, unionID, sessionKey, err := wechatExchangeCode(l.ctx, l.svcCtx, in.Scene, in.Code)
	if err != nil {
		return nil, mapWeChatError(err)
	}
	return &integration.ExchangeWeChatCodeResp{OpenId: openID, UnionId: unionID, SessionKey: sessionKey}, nil
}
