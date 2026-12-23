package logic

import (
	"context"
	"strings"
	"unicode/utf8"

	"lucky/apps/ops/internal/core"
	"lucky/apps/ops/internal/repo"
	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type OpenConsoleAccountLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewOpenConsoleAccountLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenConsoleAccountLogic {
	return &OpenConsoleAccountLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *OpenConsoleAccountLogic) OpenConsoleAccount(in *ops.OpenConsoleAccountRequest) (*ops.OpenConsoleAccountReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	username := strings.TrimSpace(in.Username)
	displayName := strings.TrimSpace(in.DisplayName)
	if displayName == "" {
		displayName = username
	}
	if username == "" || len(username) > 64 || strings.ContainsAny(username, " \t\r\n") {
		return nil, status.Error(codes.InvalidArgument, "invalid console username")
	}
	if displayName == "" || utf8.RuneCountInString(displayName) > 128 {
		return nil, status.Error(codes.InvalidArgument, "invalid console display name")
	}
	if in.Password == "" {
		return nil, status.Error(codes.InvalidArgument, "password is required")
	}
	hasher := core.DefaultArgon2idHasher()
	passwordHash, err := hasher.Hash(in.Password)
	if err != nil {
		return nil, status.Error(codes.InvalidArgument, "password must be at least 12 bytes")
	}

	roleID, accountID, err := func() (uint64, uint64, error) {
		var roleID, accountID uint64
		err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
			var exists struct {
				ID uint64 `gorm:"column:id"`
			}
			if err := tx.Raw(`SELECT id FROM console_accounts
				WHERE tenant_id = ? AND username = ? LIMIT 1`, tenant, username).Scan(&exists).Error; err != nil {
				return err
			}
			if exists.ID > 0 {
				return status.Error(codes.AlreadyExists, "console username is taken")
			}
			var err error
			roleID, err = ensureConsoleRoleTx(l.ctx, tx, tenant)
			if err != nil {
				return err
			}
			if err := tx.Exec(`INSERT INTO console_accounts
				(tenant_id, username, password_hash, display_name, status, role_version, totp_secret)
				VALUES (?, ?, ?, ?, ?, 1, '')`,
				tenant, username, passwordHash, displayName, repo.ConsoleAccountStatusEnabled).Error; err != nil {
				if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
					return status.Error(codes.AlreadyExists, "console username is taken")
				}
				return err
			}
			var row struct {
				ID uint64 `gorm:"column:id"`
			}
			if err := tx.Raw(`SELECT id FROM console_accounts
				WHERE tenant_id = ? AND username = ? LIMIT 1`, tenant, username).Scan(&row).Error; err != nil {
				return err
			}
			if row.ID == 0 {
				return status.Error(codes.Internal, "console account insert returned empty id")
			}
			accountID = row.ID
			return tx.Exec(`INSERT INTO principal_roles (account_id, role_id, tenant_id)
				VALUES (?, ?, ?)
				ON DUPLICATE KEY UPDATE account_id = VALUES(account_id)`,
				accountID, roleID, tenant).Error
		})
		return roleID, accountID, err
	}()
	if err != nil {
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, status.Error(codes.Internal, "open console account failed")
	}
	_ = roleID
	return &ops.OpenConsoleAccountReply{
		PrincipalId: accountID, TenantId: tenant, Username: username,
		RoleCode: defaultConsoleRoleCode,
	}, nil
}
