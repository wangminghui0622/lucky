package logic

import (
	"context"
	"time"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
)

type CreateConsoleUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateConsoleUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateConsoleUserLogic {
	return &CreateConsoleUserLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateConsoleUserLogic) CreateConsoleUser(in *identity.CreateConsoleUserReq) (*identity.ConsoleUser, error) {
	username := "console_" + time.Now().Format("20060102150405") + "_" + uuid.NewString()[:4]
	if in.Phone != "" {
		username = "phone_" + in.Phone
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(uuid.NewString()), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}
	nickname := in.Nickname
	if nickname == "" {
		nickname = username
	}
	user, err := l.svcCtx.Store.CreateUser(l.ctx, username, string(hash), nickname)
	if err != nil {
		return nil, err
	}
	if in.Phone != "" {
		if bindErr := setUserPhoneRecord(l.ctx, l.svcCtx, uint64(user.TenantID), uint64(user.ID), in.Phone); bindErr != nil {
			l.Logger.Errorf("bind console user phone user_id=%d: %v", user.ID, bindErr)
		}
	}
	return &identity.ConsoleUser{
		UserId: user.ID, Username: user.Username, Nickname: user.Nickname, Phone: in.Phone,
		Status: consoleUserStatusNormal, Identity: "user", PublicUserId: user.PublicID.String,
		CreatedAtUnixMillis: time.Now().UnixMilli(), UpdatedAtUnixMillis: time.Now().UnixMilli(),
	}, nil
}
