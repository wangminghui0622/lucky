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
	query := l.svcCtx.DB.WithContext(l.ctx).Table("admin_sms_records").Where("tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("(phone LIKE ? OR content LIKE ?)", like, like)
	}
	if in.Status != "" {
		query = query.Where("status = ?", in.Status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, err
	}
	var rows []smsRecordRow
	if err := query.
		Select("id, user_id, phone, scene, content, status, sent_at, created_at, error_message").
		Order("created_at DESC, id DESC").
		Limit(pageSize).
		Offset((page - 1) * pageSize).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &ops.ListSmsRecordsReply{Items: make([]*ops.SmsRecord, 0, len(rows)), Total: uint64(total)}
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
