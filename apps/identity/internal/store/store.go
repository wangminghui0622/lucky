package store

import (
	"context"
	"database/sql"
	"errors"
	"strings"

	"lucky/pkg/utils/publicid"
	"lucky/pkg/utils/tenantctx"

	"github.com/go-sql-driver/mysql"
	"gorm.io/gorm"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrDuplicate       = errors.New("duplicate")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) *Store {
	return &Store{db: db}
}

type User struct {
	ID       int64          `gorm:"column:id"`
	TenantID int64          `gorm:"column:tenant_id"`
	PublicID sql.NullString `gorm:"column:public_id"`
	Username string         `gorm:"column:username"`
	Password string         `gorm:"column:password"`
	Nickname string         `gorm:"column:nickname"`
}

func tenantID(ctx context.Context) (int64, error) {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 0, ErrUnauthenticated
	}
	return id, nil
}

func (s *Store) CreateUser(ctx context.Context, username, passwordHash, nickname string) (*User, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	username = strings.TrimSpace(username)
	if username == "" || passwordHash == "" {
		return nil, ErrDuplicate
	}
	if nickname == "" {
		nickname = username
	}
	var user User
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Exec(`INSERT INTO user_users (tenant_id, public_id, username, password, nickname, created_at, updated_at)
			VALUES (?, NULL, ?, ?, ?, NOW(), NOW())`, tenant, username, passwordHash, nickname).Error; err != nil {
			return err
		}
		if err := tx.Raw("SELECT LAST_INSERT_ID()").Scan(&user.ID).Error; err != nil {
			return err
		}
		publicID, err := publicid.EncodeUserID(user.ID)
		if err != nil {
			return err
		}
		if err := tx.Exec("UPDATE user_users SET public_id=? WHERE tenant_id=? AND id=?", publicID, tenant, user.ID).Error; err != nil {
			return err
		}
		if err := tx.Exec(`INSERT INTO user_profiles (tenant_id, user_id, created_at, updated_at)
			VALUES (?, ?, NOW(), NOW())`, tenant, user.ID).Error; err != nil {
			return err
		}
		user.TenantID = tenant
		user.PublicID = sql.NullString{String: publicID, Valid: true}
		user.Username = username
		user.Password = passwordHash
		user.Nickname = nickname
		return nil
	})
	if err != nil {
		var mysqlErr *mysql.MySQLError
		if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
			return nil, ErrDuplicate
		}
		return nil, err
	}
	return &user, nil
}

func (s *Store) GetByUsername(ctx context.Context, username string) (*User, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	return s.get(ctx, `SELECT id, tenant_id, public_id, username, password, nickname
		FROM user_users WHERE tenant_id=? AND username=?`, tenant, username)
}

func (s *Store) GetByID(ctx context.Context, userID int64) (*User, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	return s.get(ctx, `SELECT id, tenant_id, public_id, username, password, nickname
		FROM user_users WHERE tenant_id=? AND id=?`, tenant, userID)
}

func (s *Store) get(ctx context.Context, q string, args ...any) (*User, error) {
	var u User
	res := s.db.WithContext(ctx).Raw(q, args...).Scan(&u)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &u, nil
}
