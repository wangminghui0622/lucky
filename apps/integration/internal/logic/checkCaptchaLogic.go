package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CheckCaptchaLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCheckCaptchaLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CheckCaptchaLogic {
	return &CheckCaptchaLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CheckCaptchaLogic) CheckCaptcha(in *integration.CheckCaptchaReq) (*integration.CheckCaptchaResp, error) {
	if in == nil || !validCaptchaScene(in.Scene) {
		return nil, status.Error(codes.InvalidArgument, "unsupported captcha scene")
	}
	if in.TenantId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "tenant_id required")
	}
	if err := checkCaptcha(l.ctx, l.svcCtx, uint64(in.TenantId), in.Phone, in.Code); err != nil {
		return nil, mapCaptchaError(err)
	}
	return &integration.CheckCaptchaResp{}, nil
}
