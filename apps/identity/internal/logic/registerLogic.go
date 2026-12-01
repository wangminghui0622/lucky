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

type RegisterLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRegisterLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RegisterLogic {
	return &RegisterLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RegisterLogic) Register(in *identity.RegisterReq) (*identity.RegisterResp, error) {
	username := strings.TrimSpace(in.Username)
	if len(username) < 3 || len(username) > 32 || len(in.Password) < 6 || len(in.Password) > 32 {
		return nil, status.Error(codes.InvalidArgument, "invalid username or password")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(in.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, status.Error(codes.Internal, "hash password failed")
	}
	user, err := l.svcCtx.Store.CreateUser(l.ctx, username, string(hash), in.Nickname)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &identity.RegisterResp{UserId: user.ID, PublicUserId: user.PublicID.String}, nil
}
