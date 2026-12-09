package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetProfileLogic {
	return &GetProfileLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetProfileLogic) GetProfile(in *identity.GetProfileReq) (*identity.GetProfileResp, error) {
	user, err := l.svcCtx.Store.GetByID(l.ctx, in.UserId)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return &identity.GetProfileResp{
		UserId: user.ID, Username: user.Username, Nickname: user.Nickname,
		PublicUserId: user.PublicID.String, AvatarUrl: user.AvatarURL,
	}, nil
}
