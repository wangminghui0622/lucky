package logic

import (
	"context"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type UpdateConsoleUserLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateConsoleUserLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateConsoleUserLogic {
	return &UpdateConsoleUserLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateConsoleUserLogic) UpdateConsoleUser(in *identity.UpdateConsoleUserReq) (*identity.ConsoleUser, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	if nickname := strings.TrimSpace(in.Nickname); nickname != "" {
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_users").
			Where("tenant_id = ? AND id = ?", tenant, in.UserId).
			Updates(map[string]any{"nickname": nickname, "updated_at": gorm.Expr("NOW()")}).Error; err != nil {
			return nil, err
		}
	}
	var row consoleUserRow
	res := l.svcCtx.DB.WithContext(l.ctx).Table("user_users").
		Select("id, COALESCE(public_id,'') AS public_id, username, nickname, created_at, updated_at").
		Where("tenant_id = ? AND id = ?", tenant, in.UserId).
		Limit(1).
		Find(&row)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return toConsoleUser(row), nil
}
