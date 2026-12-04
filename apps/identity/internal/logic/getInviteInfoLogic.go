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
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT INTO user_invite_codes (tenant_id, user_id, code)
		VALUES (?, ?, ?) ON DUPLICATE KEY UPDATE code=VALUES(code)`, tenant, in.UserId, code).Error; err != nil {
		return nil, err
	}
	var invited int64
	var reward, pending int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*),
		COALESCE(SUM(CASE WHEN status=? THEN reward_points ELSE 0 END),0),
		COALESCE(SUM(CASE WHEN status=? THEN reward_points ELSE 0 END),0)
		FROM user_invite_records WHERE tenant_id=? AND inviter_user_id=?`,
		inviteRecordStatusRewarded, inviteRecordStatusPending, tenant, in.UserId).Row().Scan(&invited, &reward, &pending); err != nil {
		return nil, err
	}
	return &identity.GetInviteInfoResp{
		Code: code, InvitedCount: invited, RewardPoints: reward, PendingPoints: pending,
	}, nil
}
