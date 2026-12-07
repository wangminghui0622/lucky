package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListInviteRecordsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListInviteRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListInviteRecordsLogic {
	return &ListInviteRecordsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListInviteRecordsLogic) ListInviteRecords(in *identity.ListInviteRecordsReq) (*identity.ListInviteRecordsResp, error) {
	tenant, err := inviteTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id required")
	}
	var rows []struct {
		InviteeUserID int64  `gorm:"column:invitee_user_id"`
		PublicID      string `gorm:"column:public_id"`
		Nickname      string `gorm:"column:nickname"`
		RewardPoints  int64  `gorm:"column:reward_points"`
		Status        int32  `gorm:"column:status"`
		BoundAt       int64  `gorm:"column:bound_at"`
		RewardAt      int64  `gorm:"column:reward_at"`
		ExpiresAt     int64  `gorm:"column:expires_at"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("user_invite_records AS r").
		Select(`r.invitee_user_id, COALESCE(u.public_id, '') AS public_id, COALESCE(u.nickname, '') AS nickname,
			r.reward_points, r.status, UNIX_TIMESTAMP(r.bound_at) AS bound_at,
			COALESCE(UNIX_TIMESTAMP(r.reward_at), 0) AS reward_at, UNIX_TIMESTAMP(r.expires_at) AS expires_at`).
		Joins("LEFT JOIN user_users AS u ON u.tenant_id = r.tenant_id AND u.id = r.invitee_user_id").
		Where("r.tenant_id = ? AND r.inviter_user_id = ?", tenant, in.UserId).
		Order("r.bound_at DESC").
		Limit(100).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &identity.ListInviteRecordsResp{Items: make([]*identity.InviteRecordItem, 0, len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, &identity.InviteRecordItem{
			InviteeUserId:   row.InviteeUserID,
			InviteePublicId: row.PublicID,
			InviteeNickname: row.Nickname,
			RewardPoints:    row.RewardPoints,
			Status:          row.Status,
			BoundAtUnix:     row.BoundAt,
			RewardAtUnix:    row.RewardAt,
			ExpiresAtUnix:   row.ExpiresAt,
		})
	}
	return out, nil
}
