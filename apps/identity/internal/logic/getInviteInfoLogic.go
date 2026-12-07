package logic

import (
	"context"
	"fmt"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm/clause"
)

type GetInviteInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetInviteInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInviteInfoLogic {
	return &GetInviteInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func inviteTenant(ctx context.Context) (int64, error) {
	tenant, err := tenantctx.FromContext(ctx)
	if err != nil || tenant <= 0 {
		return 0, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	return tenant, nil
}

func inviteCodeFor(userID int64) string {
	return fmt.Sprintf("L%06d", userID)
}

func (l *GetInviteInfoLogic) GetInviteInfo(in *identity.GetInviteInfoReq) (*identity.GetInviteInfoResp, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	code := inviteCodeFor(in.UserId)
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_invite_codes").
		Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{"code": code})}).
		Create(map[string]any{
			"tenant_id": tenant, "user_id": in.UserId, "code": code,
		}).Error; err != nil {
		return nil, err
	}
	var stats struct {
		Invited int64 `gorm:"column:invited"`
		Reward  int64 `gorm:"column:reward"`
		Pending int64 `gorm:"column:pending"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_invite_records").
		Select("COUNT(*) AS invited, COALESCE(SUM(CASE WHEN status = ? THEN reward_points ELSE 0 END),0) AS reward, COALESCE(SUM(CASE WHEN status = ? THEN reward_points ELSE 0 END),0) AS pending",
			inviteRecordStatusRewarded, inviteRecordStatusPending).
		Where("tenant_id = ? AND inviter_user_id = ?", tenant, in.UserId).
		Scan(&stats).Error; err != nil {
		return nil, err
	}
	return &identity.GetInviteInfoResp{
		Code: code, InvitedCount: stats.Invited, RewardPoints: stats.Reward, PendingPoints: stats.Pending,
	}, nil
}
