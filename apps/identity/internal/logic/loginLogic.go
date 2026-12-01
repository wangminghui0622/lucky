package logic

import (
	"context"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type LoginLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLoginLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LoginLogic {
	return &LoginLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *LoginLogic) Login(in *identity.LoginReq) (*identity.LoginResp, error) {
	user, err := l.svcCtx.Store.GetByUsername(l.ctx, strings.TrimSpace(in.Username))
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	if bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(in.Password)) != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid credentials")
	}
	token, err := issueToken(l.svcCtx.Config.JwtSecret, user.TenantID, user.ID, user.Username, l.svcCtx.Config.JwtExpire())
	if err != nil {
		return nil, status.Error(codes.Internal, "issue token failed")
	}
	return &identity.LoginResp{UserId: user.ID, Token: token, PublicUserId: user.PublicID.String}, nil
}
