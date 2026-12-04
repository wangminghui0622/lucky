package logic

import (
	"context"
	"strings"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type BindInviteCodeLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewBindInviteCodeLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BindInviteCodeLogic {
	return &BindInviteCodeLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *BindInviteCodeLogic) BindInviteCode(in *identity.BindInviteCodeReq) (*identity.BindInviteCodeResp, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	code := strings.TrimSpace(strings.ToUpper(in.Code))
	if code == "" {
		return nil, status.Error(codes.InvalidArgument, "invite code required")
	}
	var existing int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) FROM user_invite_records
		WHERE tenant_id=? AND invitee_user_id=?`, tenant, in.UserId).Scan(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return &identity.BindInviteCodeResp{Bound: false, AlreadyBound: true}, nil
	}
	var inviterID int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT user_id FROM user_invite_codes
		WHERE tenant_id=? AND code=?`, tenant, code).Scan(&inviterID).Error; err != nil {
		return nil, err
	}
	if inviterID <= 0 {
		return nil, status.Error(codes.NotFound, "invite code not found")
	}
	if inviterID == in.UserId {
		return nil, status.Error(codes.InvalidArgument, "cannot bind your own invite code")
	}
	err = l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO user_invite_records
		(tenant_id, invitee_user_id, inviter_user_id, invite_code, reward_points, status, bound_at, expires_at)
		VALUES (?, ?, ?, ?, 10, ?, NOW(), DATE_ADD(NOW(), INTERVAL 7 DAY))`,
		tenant, in.UserId, inviterID, code, inviteRecordStatusPending).Error
	if err != nil {
		if err == gorm.ErrDuplicatedKey {
			return &identity.BindInviteCodeResp{Bound: false, AlreadyBound: true}, nil
		}
		return nil, err
	}
	return &identity.BindInviteCodeResp{Bound: true, AlreadyBound: false}, nil
}
