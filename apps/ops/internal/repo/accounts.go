package repo

import (
	"context"
	"errors"

	"lucky/apps/ops/internal/core"
	opsmodel "lucky/pkg/model_nocache/gacha_ops"

	"gorm.io/gorm"
)

type AccountStore struct {
	db    *gorm.DB
	model opsmodel.ConsoleAccountsModel
}

func NewAccountStore(db *gorm.DB) *AccountStore {
	return &AccountStore{db: db, model: opsmodel.NewConsoleAccountsModel(db)}
}

func (s *AccountStore) FindByUsername(ctx context.Context, tenantID uint64, username string) (*core.ConsoleAccount, error) {
	row, err := s.model.FindOneByTenantIdUsername(ctx, tenantID, username)
	if err != nil {
		return nil, err
	}
	return s.toAccount(ctx, row)
}

func (s *AccountStore) FindByID(ctx context.Context, tenantID, accountID uint64) (*core.ConsoleAccount, error) {
	row, err := s.model.FindOne(ctx, accountID)
	if err != nil {
		return nil, err
	}
	if row.TenantId != tenantID {
		return nil, opsmodel.ErrNotFound
	}
	return s.toAccount(ctx, row)
}

func (s *AccountStore) EnableTotp(ctx context.Context, tenantID, accountID uint64, secret string) error {
	return s.db.WithContext(ctx).Model(&opsmodel.ConsoleAccounts{}).
		Where("`id` = ? AND `tenant_id` = ?", accountID, tenantID).
		Update("totp_secret", secret).Error
}

func (s *AccountStore) ResetTotp(ctx context.Context, tenantID, accountID uint64) error {
	return s.db.WithContext(ctx).Model(&opsmodel.ConsoleAccounts{}).
		Where("`id` = ? AND `tenant_id` = ?", accountID, tenantID).
		Update("totp_secret", "").Error
}

func (s *AccountStore) toAccount(ctx context.Context, row *opsmodel.ConsoleAccounts) (*core.ConsoleAccount, error) {
	roleCodes, err := s.roleCodes(ctx, row.Id)
	if err != nil {
		return nil, err
	}
	return &core.ConsoleAccount{
		ID: row.Id, TenantID: row.TenantId, Username: row.Username, DisplayName: row.DisplayName,
		PasswordHash: row.PasswordHash, RoleCodes: roleCodes, Disabled: row.Status != ConsoleAccountStatusEnabled,
		TotpSecret: row.TotpSecret,
	}, nil
}

func (s *AccountStore) roleCodes(ctx context.Context, accountID uint64) ([]string, error) {
	var codes []string
	err := s.db.WithContext(ctx).
		Table("`principal_roles` AS pr").
		Select("r.code").
		Joins("JOIN `roles` AS r ON r.id = pr.role_id AND r.enabled = ?", RoleStatusEnabled).
		Where("pr.account_id = ?", accountID).
		Order("r.id").
		Pluck("r.code", &codes).Error
	if err != nil {
		return nil, err
	}
	return codes, nil
}

var ErrNotFound = opsmodel.ErrNotFound

func IsNotFound(err error) bool {
	return errors.Is(err, opsmodel.ErrNotFound)
}
