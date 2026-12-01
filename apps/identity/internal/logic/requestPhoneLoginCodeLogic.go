package logic

import (
	"context"
	"strings"
	"time"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type RequestPhoneLoginCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRequestPhoneLoginCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RequestPhoneLoginCodeLogic {
	return &RequestPhoneLoginCodeLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// RequestPhoneLoginCode 开发环境验证码接口：固定验证码，返回过期时间。
func (l *RequestPhoneLoginCodeLogic) RequestPhoneLoginCode(in *identity.RequestPhoneLoginCodeReq) (*identity.RequestPhoneLoginCodeResp, error) {
	if l.svcCtx.Config.PhoneLoginDevCode == "" {
		return nil, status.Error(codes.Unavailable, "手机号登录未配置")
	}
	if !phonePattern.MatchString(strings.TrimSpace(in.Phone)) {
		return nil, status.Error(codes.InvalidArgument, "手机号格式不正确")
	}
	return &identity.RequestPhoneLoginCodeResp{ExpiresAtUnix: time.Now().Add(5 * time.Minute).Unix()}, nil
}
