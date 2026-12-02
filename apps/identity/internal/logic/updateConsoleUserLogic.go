package logic

import (
	"context"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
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
		if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE user_users SET nickname=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, nickname, tenant, in.UserId).Error; err != nil {
			return nil, err
		}
	}
	var row consoleUserRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, COALESCE(public_id,'') AS public_id, username, nickname, created_at, updated_at
		FROM user_users WHERE tenant_id=? AND id=?`, tenant, in.UserId).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, status.Error(codes.NotFound, "user not found")
	}
	return toConsoleUser(row), nil
}
