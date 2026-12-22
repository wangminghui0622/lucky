package logic

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpdateProfileLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateProfileLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateProfileLogic {
	return &UpdateProfileLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func validateNickname(raw string) (string, error) {
	value := strings.TrimSpace(raw)
	if value == "" {
		return "", status.Error(codes.InvalidArgument, "nickname cannot be empty")
	}
	if utf8.RuneCountInString(value) > 32 {
		return "", status.Error(codes.InvalidArgument, "nickname too long")
	}
	for _, r := range value {
		if unicode.IsControl(r) {
			return "", status.Error(codes.InvalidArgument, "nickname contains invalid characters")
		}
	}
	return value, nil
}

func (l *UpdateProfileLogic) UpdateProfile(in *identity.UpdateProfileReq) (*identity.GetProfileResp, error) {
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	current, err := l.svcCtx.Store.GetByID(l.ctx, in.UserId)
	if err != nil {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	nickname := current.Nickname
	if strings.TrimSpace(in.Nickname) != "" {
		nickname, err = validateNickname(in.Nickname)
		if err != nil {
			return nil, err
		}
	}
	avatar := strings.TrimSpace(in.AvatarUrl)
	if avatar == "" {
		avatar = current.AvatarURL
	}
	if len(avatar) > 512 {
		return nil, status.Error(codes.InvalidArgument, "avatar url too long")
	}
	updated, err := l.svcCtx.Store.UpdateProfile(l.ctx, in.UserId, nickname, avatar)
	if err != nil {
		return nil, status.Error(codes.Internal, "update profile failed")
	}
	return &identity.GetProfileResp{
		UserId: updated.ID, Username: updated.Username, Nickname: updated.Nickname,
		PublicUserId: updated.PublicID.String, AvatarUrl: updated.AvatarURL,
	}, nil
}
