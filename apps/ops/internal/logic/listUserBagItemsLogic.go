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

type ListUserBagItemsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListUserBagItemsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserBagItemsLogic {
	return &ListUserBagItemsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListUserBagItemsLogic) ListUserBagItems(in *ops.ListUserBagItemsRequest) (*ops.ListUserBagItemsReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	where := []string{"f.tenant_id=?"}
	args := []any{tenant}
	if userID := strings.TrimSpace(in.UserId); userID != "" {
		if parsed, err := strconv.ParseUint(userID, 10, 64); err == nil {
			where = append(where, "f.user_id=?")
			args = append(args, parsed)
		} else {
			where = append(where, "u.public_id=?")
			args = append(args, userID)
		}
	}
	if nickname := strings.TrimSpace(in.Nickname); nickname != "" {
		where = append(where, "u.nickname LIKE ?")
		args = append(args, "%"+nickname+"%")
	}
	if in.PhoneUserId > 0 {
		where = append(where, "f.user_id=?")
		args = append(args, in.PhoneUserId)
	}
	if in.Channel != "" {
		where = append(where, "f.channel=?")
		args = append(args, in.Channel)
	}
	if itemName := strings.TrimSpace(in.ItemName); itemName != "" {
		where = append(where, "f.item_name LIKE ?")
		args = append(args, "%"+itemName+"%")
	}
	if in.Status != StatusUnspecified {
		where = append(where, "f.status=?")
		args = append(args, in.Status)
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
	order := "f.created_at DESC, f.id DESC"
	if in.Sort == "cost_desc" {
		order = "f.cost_fen DESC, f.id DESC"
	}
	base := ` FROM gacha_ops.admin_user_bag_items f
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
		ID        uint64    `gorm:"column:id"`
		UserID    uint64    `gorm:"column:user_id"`
		Nickname  string    `gorm:"column:nickname"`
		ItemName  string    `gorm:"column:item_name"`
		Level     string    `gorm:"column:level"`
		Status    int32     `gorm:"column:status"`
		CoverURL  string    `gorm:"column:cover_url"`
		CostFen   int64     `gorm:"column:cost_fen"`
		Channel   string    `gorm:"column:channel"`
		CreatedAt time.Time `gorm:"column:created_at"`
	}
	query := `SELECT f.id, f.user_id, COALESCE(u.nickname,'') AS nickname, f.item_name, f.level, f.status,
		f.cover_url, f.cost_fen, f.channel, f.created_at` + base + ` ORDER BY ` + order + ` LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListUserBagItemsReply{Items: make([]*ops.UserBagItem, 0, len(rows)), Total: uint64(total.Count)}
	for _, row := range rows {
		out.Items = append(out.Items, &ops.UserBagItem{
			Id: row.ID, UserId: row.UserID, Nickname: row.Nickname, ItemName: row.ItemName,
			Level: row.Level, Status: row.Status, CoverUrl: row.CoverURL, CostFen: row.CostFen,
			Channel: row.Channel, CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
		})
	}
	return out, nil
}
