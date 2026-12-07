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
	"gorm.io/gorm/clause"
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
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_invite_records").
		Where("tenant_id = ? AND invitee_user_id = ?", tenant, in.UserId).
		Count(&existing).Error; err != nil {
		return nil, err
	}
	if existing > 0 {
		return &identity.BindInviteCodeResp{Bound: false, AlreadyBound: true}, nil
	}
	var inviterID int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_invite_codes").
		Select("user_id").
		Where("tenant_id = ? AND code = ?", tenant, code).
		Limit(1).
		Scan(&inviterID).Error; err != nil {
		return nil, err
	}
	if inviterID <= 0 {
		return nil, status.Error(codes.NotFound, "invite code not found")
	}
	if inviterID == in.UserId {
		return nil, status.Error(codes.InvalidArgument, "cannot bind your own invite code")
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("user_invite_records").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"invitee_user_id": gorm.Expr("invitee_user_id")})}).
		Create(map[string]any{
			"tenant_id": tenant, "invitee_user_id": in.UserId, "inviter_user_id": inviterID,
			"invite_code": code, "reward_points": 10, "status": inviteRecordStatusPending,
			"bound_at": gorm.Expr("NOW()"), "expires_at": gorm.Expr("DATE_ADD(NOW(), INTERVAL 7 DAY)"),
		})
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return &identity.BindInviteCodeResp{Bound: false, AlreadyBound: true}, nil
	}
	return &identity.BindInviteCodeResp{Bound: true, AlreadyBound: false}, nil
}
