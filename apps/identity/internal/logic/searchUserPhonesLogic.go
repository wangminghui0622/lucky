package logic

import (
	"context"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/phonecrypto"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const maxPhoneSearchCandidates = 500

type SearchUserPhonesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSearchUserPhonesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SearchUserPhonesLogic {
	return &SearchUserPhonesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *SearchUserPhonesLogic) SearchUserPhones(in *identity.SearchUserPhonesReq) (*identity.SearchUserPhonesResp, error) {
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
	fragment := strings.TrimSpace(in.Fragment)
	tokens, err := l.svcCtx.PhoneCodec.SearchTokens(tenant, fragment)
	if err != nil {
		return nil, mapPhoneError(err)
	}
	var padded [8][]byte
	for i := range padded {
		padded[i] = tokens[0][:]
	}
	for i, token := range tokens {
		if i < len(padded) {
			padded[i] = token[:]
		}
	}
	version := l.svcCtx.PhoneCodec.IndexVersion()
	args := []any{tenant, version}
	for i := range padded {
		args = append(args, padded[i])
	}
	args = append(args, int64(len(tokens)), maxPhoneSearchCandidates+1, tenant, version)
	var rows []struct {
		UserID       uint64 `gorm:"column:user_id"`
		Ciphertext   []byte `gorm:"column:ciphertext"`
		Nonce        []byte `gorm:"column:nonce"`
		EncKeyID     string `gorm:"column:enc_key_id"`
		IndexVersion uint16 `gorm:"column:index_version"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT p.user_id, p.ciphertext, p.nonce, p.enc_key_id, p.index_version
		FROM user_phones p
		JOIN (
			SELECT user_id FROM user_phone_grams
			WHERE tenant_id=? AND index_version=? AND gram_token IN (?,?,?,?,?,?,?,?)
			GROUP BY user_id HAVING COUNT(DISTINCT gram_token)=?
			LIMIT ?
		) cand ON cand.user_id=p.user_id
		WHERE p.tenant_id=? AND p.index_version=?`, args...).Scan(&rows).Error; err != nil {
		return nil, mapPhoneError(err)
	}
	if len(rows) > maxPhoneSearchCandidates {
		return nil, status.Error(codes.ResourceExhausted, "phone search too broad")
	}
	hits := make([]*identity.PhoneSearchHit, 0)
	for _, row := range rows {
		phone, openErr := l.svcCtx.PhoneCodec.Open(tenant, row.UserID, phonecrypto.Record{
			Ciphertext: row.Ciphertext, Nonce: row.Nonce, EncKeyID: row.EncKeyID, IndexVersion: row.IndexVersion,
		})
		if openErr != nil {
			continue
		}
		if !strings.Contains(phone, fragment) {
			continue
		}
		hits = append(hits, &identity.PhoneSearchHit{
			UserId: int64(row.UserID), MaskedPhone: phone[:3] + "****" + phone[7:],
		})
	}
	return &identity.SearchUserPhonesResp{Hits: hits}, nil
}
