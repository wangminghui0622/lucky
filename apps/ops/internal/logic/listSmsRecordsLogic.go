package logic

import (
	"context"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListSmsRecordsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListSmsRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListSmsRecordsLogic {
	return &ListSmsRecordsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListSmsRecordsLogic) ListSmsRecords(in *ops.ListSmsRecordsRequest) (*ops.ListSmsRecordsReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	where := []string{"tenant_id=?"}
	args := []any{tenant}
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		where = append(where, "(phone LIKE ? OR content LIKE ?)")
		args = append(args, "%"+keyword+"%", "%"+keyword+"%")
	}
	if in.Status != "" {
		where = append(where, "status=?")
		args = append(args, in.Status)
	}
	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 15
	}
	if pageSize > 100 {
		pageSize = 100
	}
	base := ` FROM admin_sms_records WHERE ` + strings.Join(where, " AND ")
	var total struct {
		Count int64 `gorm:"column:count"`
	}
	countArgs := append([]any{}, args...)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, countArgs...).Scan(&total).Error; err != nil {
		return nil, err
	}
	var rows []smsRecordRow
	query := `SELECT id, user_id, phone, scene, content, status, sent_at, created_at, error_message` +
		base + ` ORDER BY created_at DESC, id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListSmsRecordsReply{Items: make([]*ops.SmsRecord, 0, len(rows)), Total: uint64(total.Count)}
	for _, row := range rows {
		item := &ops.SmsRecord{
			Id: row.ID, UserId: row.UserID, Phone: row.Phone, Scene: row.Scene, Content: row.Content,
			Status: row.Status, CreatedAtUnixMillis: row.CreatedAt.UnixMilli(), ErrorMessage: row.ErrorMessage,
		}
		if row.SentAt != nil {
			item.SentAtUnixMillis = row.SentAt.UnixMilli()
		}
		out.Items = append(out.Items, item)
	}
	return out, nil
}
