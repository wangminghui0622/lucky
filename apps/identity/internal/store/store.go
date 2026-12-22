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
	ID        int64          `gorm:"column:id"`
	TenantID  int64          `gorm:"column:tenant_id"`
	PublicID  sql.NullString `gorm:"column:public_id"`
	Username  string         `gorm:"column:username"`
	Password  string         `gorm:"column:password"`
	Nickname  string         `gorm:"column:nickname"`
	AvatarURL string         `gorm:"column:avatar_url"`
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
	user := User{TenantID: tenant, Username: username, Password: passwordHash, Nickname: nickname}
	err = s.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.WithContext(ctx).Table("user_users").Create(&user).Error; err != nil {
			return err
		}
		publicID, err := publicid.EncodeUserID(user.ID)
		if err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Table("user_users").
			Where("tenant_id = ? AND id = ?", tenant, user.ID).
			Update("public_id", publicID).Error; err != nil {
			return err
		}
		if err := tx.WithContext(ctx).Table("user_profiles").Create(map[string]any{
			"tenant_id": tenant, "user_id": user.ID,
			"created_at": gorm.Expr("NOW()"), "updated_at": gorm.Expr("NOW()"),
		}).Error; err != nil {
			return err
		}
		user.PublicID = sql.NullString{String: publicID, Valid: true}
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
	return s.get(ctx, "username", username)
}

func (s *Store) GetByID(ctx context.Context, userID int64) (*User, error) {
	return s.get(ctx, "id", userID)
}

func (s *Store) UpdateProfile(ctx context.Context, userID int64, nickname, avatarURL string) (*User, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	res := s.db.WithContext(ctx).Table("user_users").
		Where("tenant_id = ? AND id = ?", tenant, userID).
		Updates(map[string]any{"nickname": nickname, "avatar_url": avatarURL})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		if _, err := s.GetByID(ctx, userID); err != nil {
			return nil, err
		}
	}
	return s.GetByID(ctx, userID)
}

func (s *Store) get(ctx context.Context, column string, value any) (*User, error) {
	tenant, err := tenantID(ctx)
	if err != nil {
		return nil, err
	}
	var u User
	res := s.db.WithContext(ctx).Table("user_users").
		Select("id, tenant_id, public_id, username, password, nickname, avatar_url").
		Where("tenant_id = ? AND "+column+" = ?", tenant, value).
		Limit(1).
		Find(&u)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &u, nil
}
