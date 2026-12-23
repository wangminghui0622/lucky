package logic

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/store"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

var phonePattern = regexp.MustCompile(`^1[3-9]\d{9}$`)

type LoginWithPhoneCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginWithPhoneCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginWithPhoneCodeLogic {
	return &LoginWithPhoneCodeLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

// LoginWithPhoneCode 开发手机号登录：固定验证码；手机号首次登录自动建号。
func (l *LoginWithPhoneCodeLogic) LoginWithPhoneCode(in *identity.LoginWithPhoneCodeReq) (*identity.LoginResp, error) {
	phone := strings.TrimSpace(in.Phone)
	if !phonePattern.MatchString(phone) {
		return nil, status.Error(codes.InvalidArgument, "手机号格式不正确")
	}
	if l.svcCtx.Config.PhoneLoginDevCode == "" || in.Code != l.svcCtx.Config.PhoneLoginDevCode {
		return nil, status.Error(codes.Unauthenticated, "验证码错误")
	}

	username := "phone_" + phone
	user, err := l.svcCtx.Store.GetByUsername(l.ctx, username)
	if err != nil {
		if !errors.Is(err, store.ErrNotFound) {
			return nil, mapError(l.ctx, err)
		}
		hash, hashErr := bcrypt.GenerateFromPassword([]byte("lucky-phone-"+phone+"-dev"), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, status.Error(codes.Internal, "创建用户失败")
		}
		user, err = l.svcCtx.Store.CreateUser(l.ctx, username, string(hash), phone)
		if err != nil {
			// 并发首次登录可能撞唯一键，重查一次。
			user, err = l.svcCtx.Store.GetByUsername(l.ctx, username)
			if err != nil {
				return nil, mapError(l.ctx, err)
			}
		}
	}

	if err := setUserPhoneRecord(l.ctx, l.svcCtx, uint64(user.TenantID), uint64(user.ID), phone); err != nil {
		l.Logger.Errorf("bind phone login user tenant=%d user_id=%d: %v", user.TenantID, user.ID, err)
	}

	token, err := issueToken(l.svcCtx.Config.JwtSecret, user.TenantID, user.ID, user.Username, l.svcCtx.Config.JwtExpire())
	if err != nil {
		return nil, status.Error(codes.Internal, "签发令牌失败")
	}
	return &identity.LoginResp{UserId: user.ID, Token: token, PublicUserId: user.PublicID.String}, nil
}
