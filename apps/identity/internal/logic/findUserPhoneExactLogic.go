package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/phonecrypto"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type FindUserPhoneExactLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewFindUserPhoneExactLogic(ctx context.Context, svcCtx *svc.ServiceContext) *FindUserPhoneExactLogic {
	return &FindUserPhoneExactLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *FindUserPhoneExactLogic) FindUserPhoneExact(in *identity.FindUserPhoneExactReq) (*identity.FindUserPhoneExactResp, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	tenant, err := resolvePhoneTenant(l.ctx, in.TenantId)
	if err != nil {
		return nil, err
	}
	if l.svcCtx.PhoneCodec == nil {
		return nil, status.Error(codes.Internal, "phone codec not configured")
	}
	normalized, err := phonecrypto.NormalizeCNMobile(in.Phone)
	if err != nil {
		return nil, mapPhoneError(err)
	}
	token, err := l.svcCtx.PhoneCodec.Exact(tenant, normalized)
	if err != nil {
		return nil, mapPhoneError(err)
	}
	var row struct {
		UserID       uint64 `gorm:"column:user_id"`
		Ciphertext   []byte `gorm:"column:ciphertext"`
		Nonce        []byte `gorm:"column:nonce"`
		EncKeyID     string `gorm:"column:enc_key_id"`
		IndexVersion uint16 `gorm:"column:index_version"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT user_id, ciphertext, nonce, enc_key_id, index_version
		FROM user_phones WHERE tenant_id=? AND index_version=? AND exact_token=? LIMIT 1`,
		tenant, l.svcCtx.PhoneCodec.IndexVersion(), token[:]).Scan(&row)
	if res.Error != nil {
		return nil, mapPhoneError(res.Error)
	}
	if row.UserID == 0 {
		return &identity.FindUserPhoneExactResp{UserId: 0}, nil
	}
	decrypted, err := l.svcCtx.PhoneCodec.Open(tenant, row.UserID, phonecrypto.Record{
		Ciphertext: row.Ciphertext, Nonce: row.Nonce, EncKeyID: row.EncKeyID, IndexVersion: row.IndexVersion,
	})
	if err != nil || decrypted != normalized {
		return &identity.FindUserPhoneExactResp{UserId: 0}, nil
	}
	return &identity.FindUserPhoneExactResp{UserId: int64(row.UserID)}, nil
}
