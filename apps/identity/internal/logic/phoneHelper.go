package logic

import (
	"context"
	"errors"
	"strings"

	"lucky/apps/identity/internal/phonecrypto"
	"lucky/apps/identity/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/go-sql-driver/mysql"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

func resolvePhoneTenant(ctx context.Context, requested int64) (uint64, error) {
	if requested > 0 {
		return uint64(requested), nil
	}
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return uint64(tenant), nil
	}
	return 0, status.Error(codes.InvalidArgument, "tenant required")
}

func isDuplicateKeyErr(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}

func mapPhoneError(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := status.FromError(err); ok {
		return err
	}
	switch {
	case errors.Is(err, phonecrypto.ErrInvalidPhone):
		return status.Error(codes.InvalidArgument, "invalid phone or fragment")
	case isDuplicateKeyErr(err), strings.Contains(strings.ToLower(err.Error()), "duplicate"):
		return status.Error(codes.AlreadyExists, "phone already bound")
	case errors.Is(err, gorm.ErrRecordNotFound):
		return status.Error(codes.NotFound, "phone not found")
	default:
		return status.Error(codes.Internal, "phone operation failed")
	}
}

// setUserPhoneRecord stores the encrypted phone and blind indexes atomically,
// enforcing one phone per tenant through the exact-token unique key.
func setUserPhoneRecord(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID uint64, rawPhone string) error {
	if svcCtx == nil || svcCtx.PhoneCodec == nil || tenant == 0 || userID == 0 {
		return status.Error(codes.InvalidArgument, "tenant and phone required")
	}
	sealed, err := svcCtx.PhoneCodec.Seal(tenant, userID, rawPhone)
	if err != nil {
		return mapPhoneError(err)
	}
	err = svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing struct {
			UserID uint64 `gorm:"column:user_id"`
		}
		res := tx.Raw(`SELECT user_id FROM user_phones
			WHERE tenant_id=? AND index_version=? AND exact_token=? LIMIT 1 FOR UPDATE`,
			tenant, sealed.IndexVersion, sealed.ExactToken[:]).Scan(&existing)
		if res.Error != nil {
			return res.Error
		}
		if existing.UserID != 0 && existing.UserID != userID {
			return status.Error(codes.AlreadyExists, "phone already bound")
		}
		if err := tx.Exec(`INSERT INTO user_phones
			(tenant_id, user_id, ciphertext, nonce, enc_key_id, index_version, exact_token, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, NOW(), NOW())
			ON DUPLICATE KEY UPDATE
			  ciphertext=VALUES(ciphertext), nonce=VALUES(nonce), enc_key_id=VALUES(enc_key_id),
			  index_version=VALUES(index_version), exact_token=VALUES(exact_token), updated_at=NOW()`,
			tenant, userID, sealed.Ciphertext, sealed.Nonce, sealed.EncKeyID,
			sealed.IndexVersion, sealed.ExactToken[:]).Error; err != nil {
			return err
		}
		if err := tx.Exec(`DELETE FROM user_phone_grams WHERE tenant_id=? AND user_id=?`,
			tenant, userID).Error; err != nil {
			return err
		}
		for _, token := range sealed.GramTokens {
			if err := tx.Exec(`INSERT INTO user_phone_grams
				(tenant_id, index_version, gram_token, user_id) VALUES (?, ?, ?, ?)`,
				tenant, sealed.IndexVersion, token[:], userID).Error; err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return mapPhoneError(err)
	}
	return nil
}
