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

type SendCaptchaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSendCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SendCaptchaLogic {
	return &SendCaptchaLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func mapCaptchaError(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, errCaptchaBusy):
		return status.Error(codes.ResourceExhausted, err.Error())
	case errors.Is(err, errCaptchaInvalidPhone), errors.Is(err, errCaptchaInvalid):
		return status.Error(codes.InvalidArgument, err.Error())
	case errors.Is(err, errCaptchaDisabled):
		return status.Error(codes.FailedPrecondition, err.Error())
	default:
		return status.Error(codes.Internal, "sms: "+err.Error())
	}
}

func validCaptchaScene(scene integration.CaptchaScene) bool {
	return scene == integration.CaptchaScene_CAPTCHA_SCENE_UNSPECIFIED ||
		scene == integration.CaptchaScene_CAPTCHA_SCENE_LOGIN
}

func (l *SendCaptchaLogic) SendCaptcha(in *integration.SendCaptchaReq) (*integration.SendCaptchaResp, error) {
	if in == nil || !validCaptchaScene(in.Scene) {
		return nil, status.Error(codes.InvalidArgument, "unsupported captcha scene")
	}
	if in.TenantId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant_id required")
	}
	expiresAt, err := sendCaptcha(l.ctx, l.svcCtx, uint64(in.TenantId), in.Phone)
	if err != nil {
		return nil, mapCaptchaError(err)
	}
	return &integration.SendCaptchaResp{ExpiresAtUnix: expiresAt.Unix()}, nil
}
