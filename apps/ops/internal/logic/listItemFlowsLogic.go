package logic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListItemFlowsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListItemFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListItemFlowsLogic {
	return &ListItemFlowsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListItemFlowsLogic) ListItemFlows(in *ops.ListItemFlowsRequest) (*ops.ListItemFlowsReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	where := []string{"f.tenant_id=?"}
	args := []any{tenant}
	if in.StartAtUnixMillis > 0 {
		where = append(where, "f.created_at>=?")
		args = append(args, time.UnixMilli(in.StartAtUnixMillis))
	}
	if in.EndAtUnixMillis > 0 {
		where = append(where, "f.created_at<=?")
		args = append(args, time.UnixMilli(in.EndAtUnixMillis))
	}
	if userID := strings.TrimSpace(in.UserId); userID != "" {
		if parsed, err := strconv.ParseUint(userID, 10, 64); err == nil {
			where = append(where, "f.user_id=?")
			args = append(args, parsed)
		} else {
			where = append(where, "u.public_id=?")
			args = append(args, userID)
		}
	}
	if in.PhoneUserId > 0 {
		where = append(where, "f.user_id=?")
		args = append(args, in.PhoneUserId)
	}
	if nickname := strings.TrimSpace(in.Nickname); nickname != "" {
		where = append(where, "u.nickname LIKE ?")
		args = append(args, "%"+nickname+"%")
	}
	if in.Channel != "" {
		where = append(where, "f.channel=?")
		args = append(args, in.Channel)
	}
	if len(in.Projects) > 0 {
		placeholders := make([]string, 0, len(in.Projects))
		for _, project := range in.Projects {
			if project == "" {
				continue
			}
			placeholders = append(placeholders, "?")
			args = append(args, project)
		}
		if len(placeholders) > 0 {
			where = append(where, "f.project IN ("+strings.Join(placeholders, ",")+")")
		}
	}
	if projectName := strings.TrimSpace(in.ProjectName); projectName != "" {
		where = append(where, "(f.project_name LIKE ? OR f.item_name LIKE ?)")
		args = append(args, "%"+projectName+"%", "%"+projectName+"%")
	}
	if in.MinBalanceFen > 0 {
		where = append(where, "f.balance_delta_fen>=?")
		args = append(args, in.MinBalanceFen)
	}
	if in.MaxBalanceFen > 0 {
		where = append(where, "f.balance_delta_fen<=?")
		args = append(args, in.MaxBalanceFen)
	}
	if in.MinCostFen > 0 {
		where = append(where, "f.cost_fen>=?")
		args = append(args, in.MinCostFen)
	}
	if in.MaxCostFen > 0 {
		where = append(where, "f.cost_fen<=?")
		args = append(args, in.MaxCostFen)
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
	base := ` FROM gacha_ops.admin_item_flows f
		LEFT JOIN gacha_identity.user_users u ON u.tenant_id=f.tenant_id AND u.id=f.user_id
		WHERE ` + strings.Join(where, " AND ")
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	countArgs := append([]any{}, args...)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, countArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []struct {
		ID              uint64    `gorm:"column:id"`
		UserID          uint64    `gorm:"column:user_id"`
		Nickname        string    `gorm:"column:nickname"`
		Project         string    `gorm:"column:project"`
		ProjectName     string    `gorm:"column:project_name"`
		ItemName        string    `gorm:"column:item_name"`
		Quantity        int64     `gorm:"column:quantity"`
		PrizeType       string    `gorm:"column:prize_type"`
		BalanceDeltaFen int64     `gorm:"column:balance_delta_fen"`
		CostFen         int64     `gorm:"column:cost_fen"`
		Channel         string    `gorm:"column:channel"`
		CreatedAt       time.Time `gorm:"column:created_at"`
	}
	query := `SELECT f.id, f.user_id, COALESCE(u.nickname,'') AS nickname, f.project, f.project_name,
		f.item_name, f.quantity, f.prize_type, f.balance_delta_fen, f.cost_fen, f.channel, f.created_at` +
		base + ` ORDER BY f.created_at DESC, f.id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListItemFlowsReply{Items: make([]*ops.ItemFlow, 0, len(rows)), Total: uint64(total.Count)}
	for _, row := range rows {
		out.Items = append(out.Items, &ops.ItemFlow{
			Id: row.ID, UserId: row.UserID, Nickname: row.Nickname, Project: row.Project,
			ProjectName: row.ProjectName, ItemName: row.ItemName, Quantity: row.Quantity,
			PrizeType: row.PrizeType, BalanceDeltaFen: row.BalanceDeltaFen, CostFen: row.CostFen,
			Channel: row.Channel, CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
		})
	}
	return out, nil
}
