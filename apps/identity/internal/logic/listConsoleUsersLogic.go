package logic

import (
	"context"
	"strings"
	"time"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListConsoleUsersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListConsoleUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListConsoleUsersLogic {
	return &ListConsoleUsersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type consoleUserRow struct {
	ID        int64     `gorm:"column:id"`
	PublicID  string    `gorm:"column:public_id"`
	Username  string    `gorm:"column:username"`
	Nickname  string    `gorm:"column:nickname"`
	CreatedAt time.Time `gorm:"column:created_at"`
	UpdatedAt time.Time `gorm:"column:updated_at"`
}

func toConsoleUser(row consoleUserRow) *identity.ConsoleUser {
	phone := ""
	if strings.HasPrefix(row.Username, "phone_") {
		phone = strings.TrimPrefix(row.Username, "phone_")
	}
	return &identity.ConsoleUser{
		UserId: row.ID, Username: row.Username, Nickname: row.Nickname, Phone: phone,
		Status: consoleUserStatusNormal, Identity: "user", CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
		UpdatedAtUnixMillis: row.UpdatedAt.UnixMilli(), PublicUserId: row.PublicID,
	}
}

func (l *ListConsoleUsersLogic) ListConsoleUsers(in *identity.ListConsoleUsersReq) (*identity.ListConsoleUsersResp, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	page := in.Page
	if page <= 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize <= 0 || pageSize > 100 {
		pageSize = 15
	}
	where := "tenant_id=?"
	args := []any{tenant}
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		where += " AND (nickname LIKE ? OR username LIKE ? OR public_id LIKE ?)"
		like := "%" + keyword + "%"
		args = append(args, like, like, like)
	}
	if phone := strings.TrimSpace(in.Phone); phone != "" {
		where += " AND username=?"
		args = append(args, "phone_"+phone)
	}
	var total int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw("SELECT COUNT(*) FROM user_users WHERE "+where, args...).Scan(&total).Error; err != nil {
		return nil, err
	}
	queryArgs := append(args, pageSize, (page-1)*pageSize)
	var rows []consoleUserRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, COALESCE(public_id,'') AS public_id, username, nickname, created_at, updated_at
		FROM user_users WHERE `+where+` ORDER BY id DESC LIMIT ? OFFSET ?`, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &identity.ListConsoleUsersResp{Items: make([]*identity.ConsoleUser, 0, len(rows)), Total: uint64(total)}
	for _, row := range rows {
		out.Items = append(out.Items, toConsoleUser(row))
	}
	return out, nil
}
