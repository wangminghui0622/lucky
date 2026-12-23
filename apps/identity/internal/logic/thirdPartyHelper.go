package logic

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/store"
	"lucky/apps/identity/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

func thirdPartyKindFromProto(kind identity.ThirdPartyKind) (int32, error) {
	switch kind {
	case identity.ThirdPartyKind_THIRD_PARTY_KIND_WECHAT_MINI_PROGRAM:
		return 1, nil
	case identity.ThirdPartyKind_THIRD_PARTY_KIND_WECHAT_APP:
		return 2, nil
	default:
		return 0, status.Error(codes.InvalidArgument, "invalid third party kind")
	}
}

func thirdPartyKindFromScene(scene identity.WeChatOAuthScene) (int32, error) {
	switch scene {
	case identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_MINI_PROGRAM:
		return 1, nil
	case identity.WeChatOAuthScene_WECHAT_OAUTH_SCENE_APP:
		return 2, nil
	default:
		return 0, status.Error(codes.InvalidArgument, "invalid wechat oauth scene")
	}
}

func thirdPartyResolve(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, kind int32, openID string) (int64, error) {
	openID = strings.TrimSpace(openID)
	if tenant == 0 || openID == "" || len(openID) > 128 {
		return 0, status.Error(codes.InvalidArgument, "tenant_id and open_id required")
	}
	var row struct {
		UserID int64 `gorm:"column:user_id"`
	}
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT user_id FROM user_third_parties
		WHERE tenant_id=? AND kind=? AND open_id=? LIMIT 1`, tenant, kind, openID).Scan(&row).Error; err != nil {
		return 0, status.Error(codes.Internal, err.Error())
	}
	return row.UserID, nil
}

func thirdPartyGet(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID uint64, kind int32) (string, string, error) {
	if tenant == 0 || userID == 0 {
		return "", "", status.Error(codes.InvalidArgument, "tenant_id and user_id required")
	}
	var row struct {
		OpenID  string `gorm:"column:open_id"`
		UnionID string `gorm:"column:union_id"`
	}
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT open_id, union_id FROM user_third_parties
		WHERE tenant_id=? AND kind=? AND user_id=? LIMIT 1`, tenant, kind, userID).Scan(&row).Error; err != nil {
		return "", "", status.Error(codes.Internal, err.Error())
	}
	return row.OpenID, row.UnionID, nil
}

func thirdPartyLink(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID uint64, kind int32, openID, unionID string) error {
	openID = strings.TrimSpace(openID)
	unionID = strings.TrimSpace(unionID)
	if unionID == "" {
		unionID = openID
	}
	if tenant == 0 || userID == 0 || openID == "" || len(openID) > 128 || len(unionID) > 128 {
		return status.Error(codes.InvalidArgument, "tenant_id, user_id and open_id required")
	}
	return svcCtx.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var user struct {
			ID uint64 `gorm:"column:id"`
		}
		if err := tx.Raw(`SELECT id FROM user_users WHERE tenant_id=? AND id=? LIMIT 1`,
			tenant, userID).Scan(&user).Error; err != nil {
			return status.Error(codes.Internal, err.Error())
		}
		if user.ID == 0 {
			return status.Error(codes.NotFound, "user not found")
		}
		var existing struct {
			ID     uint64 `gorm:"column:id"`
			UserID uint64 `gorm:"column:user_id"`
		}
		if err := tx.Raw(`SELECT id, user_id FROM user_third_parties
			WHERE tenant_id=? AND kind=? AND open_id=? LIMIT 1 FOR UPDATE`,
			tenant, kind, openID).Scan(&existing).Error; err != nil {
			return status.Error(codes.Internal, err.Error())
		}
		if existing.ID != 0 {
			if existing.UserID != userID {
				return status.Error(codes.AlreadyExists, "third party identity already linked")
			}
			return tx.Exec(`UPDATE user_third_parties SET union_id=? WHERE id=?`,
				unionID, existing.ID).Error
		}
		return tx.Exec(`INSERT INTO user_third_parties
			(tenant_id, kind, open_id, union_id, user_id, created_at)
			VALUES (?, ?, ?, ?, ?, NOW())`,
			tenant, kind, openID, unionID, userID).Error
	})
}

// wechatLoginUser resolves an existing third-party user or provisions a new
// local account and links it atomically.
func wechatLoginUser(ctx context.Context, svcCtx *svc.ServiceContext, tenant uint64, kind int32, openID, unionID string) (*store.User, error) {
	openID = strings.TrimSpace(openID)
	unionID = strings.TrimSpace(unionID)
	if unionID == "" {
		unionID = openID
	}
	tenantCtx := tenantctx.WithTenant(ctx, int64(tenant))
	if userID, err := thirdPartyResolve(ctx, svcCtx, tenant, kind, openID); err != nil {
		return nil, err
	} else if userID > 0 {
		user, err := svcCtx.Store.GetByID(tenantCtx, userID)
		if err == nil {
			return user, nil
		}
		if !errors.Is(err, store.ErrNotFound) {
			return nil, mapError(ctx, err)
		}
	}
	tag := "mini"
	if kind == 2 {
		tag = "app"
	}
	sum := sha256.Sum256([]byte("wechat:" + strings.TrimSpace(openID) + ":" + tag))
	username := "wx_" + tag + "_" + hex.EncodeToString(sum[:])[:20]
	if len(username) > 32 {
		username = username[:32]
	}
	var user *store.User
	existing, findErr := svcCtx.Store.GetByUsername(tenantCtx, username)
	if findErr == nil {
		user = existing
	} else if !errors.Is(findErr, store.ErrNotFound) {
		return nil, mapError(ctx, findErr)
	} else {
		hash, hashErr := bcrypt.GenerateFromPassword([]byte(uuid.NewString()), bcrypt.DefaultCost)
		if hashErr != nil {
			return nil, status.Error(codes.Internal, "hash password failed")
		}
		nickname := "微信用户" + hex.EncodeToString(sum[:])[:4]
		created, createErr := svcCtx.Store.CreateUser(tenantCtx, username, string(hash), nickname)
		if createErr != nil {
			if errors.Is(createErr, store.ErrDuplicate) {
				existing, retryErr := svcCtx.Store.GetByUsername(tenantCtx, username)
				if retryErr != nil {
					return nil, mapError(ctx, retryErr)
				}
				user = existing
			} else {
				return nil, mapError(ctx, createErr)
			}
		} else {
			user = created
		}
	}
	if err := thirdPartyLink(ctx, svcCtx, tenant, uint64(user.ID), kind, openID, unionID); err != nil {
		if status.Code(err) == codes.AlreadyExists {
			if userID, resolveErr := thirdPartyResolve(ctx, svcCtx, tenant, kind, openID); resolveErr == nil && userID > 0 {
				if linked, getErr := svcCtx.Store.GetByID(tenantCtx, userID); getErr == nil {
					return linked, nil
				}
			}
		}
		return nil, err
	}
	return user, nil
}
