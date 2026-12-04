package logic

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetInviteReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetInviteReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInviteReportLogic {
	return &GetInviteReportLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetInviteReportLogic) GetInviteReport(in *ops.InviteReportRequest) (*ops.InviteReportReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	start, end, err := parseReportRange(in.StartDate, in.EndDate)
	if err != nil {
		return nil, err
	}
	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	from := start.UTC()
	to := end.AddDate(0, 0, 1).UTC()
	where := []string{"ir.tenant_id=?", "ir.bound_at>=?", "ir.bound_at<?"}
	args := []any{tenant, from, to}
	var userID uint64
	if value := strings.TrimSpace(in.UserId); value != "" {
		if parsed, parseErr := strconv.ParseUint(value, 10, 64); parseErr == nil {
			userID = parsed
		}
	}
	if userID > 0 {
		switch in.UserType {
		case 1:
			where = append(where, "ir.invitee_user_id=?")
			args = append(args, userID)
		case 2:
			where = append(where, "ir.inviter_user_id=?")
			args = append(args, userID)
		default:
			where = append(where, "(ir.invitee_user_id=? OR ir.inviter_user_id=?)")
			args = append(args, userID, userID)
		}
	}
	if in.PhoneUserId > 0 {
		switch in.UserType {
		case 1:
			where = append(where, "ir.invitee_user_id=?")
			args = append(args, in.PhoneUserId)
		case 2:
			where = append(where, "ir.inviter_user_id=?")
			args = append(args, in.PhoneUserId)
		default:
			where = append(where, "(ir.invitee_user_id=? OR ir.inviter_user_id=?)")
			args = append(args, in.PhoneUserId, in.PhoneUserId)
		}
	}
	if keyword := strings.TrimSpace(in.Nickname); keyword != "" {
		like := "%" + keyword + "%"
		switch in.UserType {
		case 1:
			where = append(where, "iu.nickname LIKE ?")
			args = append(args, like)
		case 2:
			where = append(where, "vu.nickname LIKE ?")
			args = append(args, like)
		default:
			where = append(where, "(iu.nickname LIKE ? OR vu.nickname LIKE ?)")
			args = append(args, like, like)
		}
	}
	whereSQL := strings.Join(where, " AND ")
	baseJoin := ` FROM gacha_identity.user_invite_records ir
		JOIN gacha_identity.user_users iu ON iu.tenant_id=ir.tenant_id AND iu.id=ir.invitee_user_id
		JOIN gacha_identity.user_users vu ON vu.tenant_id=ir.tenant_id AND vu.id=ir.inviter_user_id
		LEFT JOIN (
			SELECT user_id, COALESCE(SUM(amount_fen), 0) AS amount
			FROM gacha_trade.orders WHERE tenant_id=? AND payment_status=? GROUP BY user_id
		) spend ON spend.user_id=ir.invitee_user_id
		WHERE ` + whereSQL
	countArgs := append([]any{tenant, TradeOrderPaymentStatusPaid}, args...)
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+baseJoin, countArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}
	query := `SELECT DATE_FORMAT(DATE_ADD(ir.bound_at, INTERVAL 8 HOUR), '%Y-%m-%d') AS date,
		ir.invitee_user_id, COALESCE(iu.nickname, '') AS invitee_nickname,
		ir.inviter_user_id, COALESCE(vu.nickname, '') AS inviter_nickname,
		COALESCE(spend.amount, 0) AS invitee_draw_amount_fen` + baseJoin +
		` ORDER BY ir.bound_at DESC, ir.invitee_user_id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, countArgs...), pageSize, (page-1)*pageSize)
	var rows []struct {
		Date                 string `gorm:"column:date"`
		InviteeUserID        uint64 `gorm:"column:invitee_user_id"`
		InviteeNickname      string `gorm:"column:invitee_nickname"`
		InviterUserID        uint64 `gorm:"column:inviter_user_id"`
		InviterNickname      string `gorm:"column:inviter_nickname"`
		InviteeDrawAmountFen int64  `gorm:"column:invitee_draw_amount_fen"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.InviteReportReply{Rows: make([]*ops.InviteReportRow, 0, len(rows)), Total: uint64(total.Count)}
	for _, row := range rows {
		out.Rows = append(out.Rows, &ops.InviteReportRow{
			Date: row.Date, InviteeUserId: row.InviteeUserID, InviteeNickname: row.InviteeNickname,
			InviterUserId: row.InviterUserID, InviterNickname: row.InviterNickname,
			InviteeDrawAmountFen: row.InviteeDrawAmountFen,
		})
	}
	return out, nil
}
