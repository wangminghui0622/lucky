package logic

import (
	"context"
	"errors"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/phonecrypto"
	"lucky/apps/identity/internal/store"
	"lucky/apps/identity/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"golang.org/x/crypto/bcrypt"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SetUserPhoneLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetUserPhoneLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetUserPhoneLogic {
	return &SetUserPhoneLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SetUserPhoneLogic) SetUserPhone(in *identity.SetUserPhoneReq) (*identity.SetUserPhoneResp, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	tenant, err := resolvePhoneTenant(l.ctx, in.TenantId)
	if err != nil {
		return nil, err
	}
	phone, err := phonecrypto.NormalizeCNMobile(in.Phone)
	if err != nil {
		return nil, mapPhoneError(err)
	}
	tenantCtx := tenantctx.WithTenant(l.ctx, int64(tenant))
	userID := uint64(in.UserId)
	if in.UserId < 0 {
		return nil, status.Error(codes.InvalidArgument, "invalid user_id")
	}
	if userID == 0 {
		// Reuse an existing phone account if present, otherwise create one.
		if existing, findErr := l.svcCtx.Store.GetByUsername(tenantCtx, "phone_"+phone); findErr == nil {
			userID = uint64(existing.ID)
		} else if !errors.Is(findErr, store.ErrNotFound) {
			return nil, mapError(l.ctx, findErr)
		} else {
			hash, hashErr := bcrypt.GenerateFromPassword([]byte(uuid.NewString()), bcrypt.DefaultCost)
			if hashErr != nil {
				return nil, status.Error(codes.Internal, "create phone user failed")
			}
			created, createErr := l.svcCtx.Store.CreateUser(tenantCtx, "phone_"+phone, string(hash), phone)
			if createErr != nil {
				if errors.Is(createErr, store.ErrDuplicate) {
					existing, retryErr := l.svcCtx.Store.GetByUsername(tenantCtx, "phone_"+phone)
					if retryErr != nil {
						return nil, mapError(l.ctx, retryErr)
					}
					userID = uint64(existing.ID)
				} else {
					return nil, mapError(l.ctx, createErr)
				}
			} else {
				userID = uint64(created.ID)
			}
		}
	} else {
		if _, err := l.svcCtx.Store.GetByID(tenantCtx, in.UserId); err != nil {
			return nil, status.Error(codes.NotFound, "user not found")
		}
	}
	if err := setUserPhoneRecord(l.ctx, l.svcCtx, tenant, userID, phone); err != nil {
		return nil, err
	}
	return &identity.SetUserPhoneResp{UserId: int64(userID)}, nil
}
