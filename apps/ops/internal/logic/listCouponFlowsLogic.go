package logic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListCouponFlowsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponFlowsLogic {
	return &ListCouponFlowsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type couponFlowRow struct {
	ID           uint64    `gorm:"column:id"`
	CreatedAt    time.Time `gorm:"column:created_at"`
	UserCouponID uint64    `gorm:"column:user_coupon_id"`
	CouponNo     string    `gorm:"column:coupon_no"`
	CouponKind   int32     `gorm:"column:coupon_kind"`
	CouponName   string    `gorm:"column:coupon_name"`
	UserID       uint64    `gorm:"column:user_id"`
	Nickname     string    `gorm:"column:nickname"`
	EventType    string    `gorm:"column:event_type"`
	DiscountFen  int64     `gorm:"column:discount_fen"`
	OrderID      string    `gorm:"column:order_id"`
	Remark       string    `gorm:"column:remark"`
}

func (l *ListCouponFlowsLogic) ListCouponFlows(in *ops.ListCouponFlowsRequest) (*ops.ListCouponFlowsReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	where := []string{"l.tenant_id=?", "l.user_coupon_id>0"}
	args := []any{tenant}
	if in.StartAtUnixMillis > 0 {
		where = append(where, "l.created_at>=?")
		args = append(args, time.UnixMilli(in.StartAtUnixMillis))
	}
	if in.EndAtUnixMillis > 0 {
		where = append(where, "l.created_at<=?")
		args = append(args, time.UnixMilli(in.EndAtUnixMillis))
	}
	if userID := strings.TrimSpace(in.UserId); userID != "" {
		if parsed, err := strconv.ParseUint(userID, 10, 64); err == nil {
			where = append(where, "l.user_id=?")
			args = append(args, parsed)
		} else {
			where = append(where, "u.public_id=?")
			args = append(args, userID)
		}
	}
	if in.PhoneUserId > 0 {
		where = append(where, "l.user_id=?")
		args = append(args, in.PhoneUserId)
	}
	if nickname := strings.TrimSpace(in.Nickname); nickname != "" {
		where = append(where, "u.nickname LIKE ?")
		args = append(args, "%"+nickname+"%")
	}
	if couponID := strings.TrimSpace(in.CouponId); couponID != "" {
		if parsed, err := strconv.ParseUint(couponID, 10, 64); err == nil {
			where = append(where, "l.user_coupon_id=?")
			args = append(args, parsed)
		} else {
			where = append(where, "uc.coupon_no=?")
			args = append(args, couponID)
		}
	}
	if in.CouponKind > 0 {
		where = append(where, "t.kind=?")
		args = append(args, in.CouponKind)
	}
	if couponName := strings.TrimSpace(in.CouponName); couponName != "" {
		where = append(where, "t.name LIKE ?")
		args = append(args, "%"+couponName+"%")
	}
	if eventType := strings.TrimSpace(in.EventType); eventType != "" {
		where = append(where, "l.event_type=?")
		args = append(args, eventType)
	}

	base := ` FROM gacha_marketing.coupon_ledger l
		LEFT JOIN gacha_marketing.user_coupons uc
		  ON uc.tenant_id=l.tenant_id AND uc.id=l.user_coupon_id
		LEFT JOIN gacha_marketing.coupon_templates t
		  ON t.tenant_id=uc.tenant_id AND t.template_no=uc.template_no
		LEFT JOIN gacha_identity.user_users u
		  ON u.tenant_id=l.tenant_id AND u.id=l.user_id
		WHERE ` + strings.Join(where, " AND ")

	var total struct {
		Count int64 `gorm:"column:count"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) AS count`+base, args...).Scan(&total).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 500 {
		pageSize = 500
	}
	query := `SELECT l.id, l.created_at, l.user_coupon_id, COALESCE(uc.coupon_no,'') AS coupon_no,
		COALESCE(t.kind,0) AS coupon_kind, COALESCE(t.name,'') AS coupon_name,
		l.user_id, COALESCE(u.nickname,'') AS nickname, l.event_type,
		COALESCE((
		  SELECT o.coupon_discount_fen FROM gacha_trade.orders o
		  WHERE o.tenant_id=l.tenant_id AND o.quote_token=l.order_id LIMIT 1
		), (
		  SELECT q.coupon_discount_fen FROM gacha_marketing.quote_locks q
		  WHERE q.tenant_id=l.tenant_id AND q.quote_token=l.order_id LIMIT 1
		), 0) AS discount_fen,
		l.order_id, l.remark` + base + ` ORDER BY l.id DESC LIMIT ? OFFSET ?`
	queryArgs := append(append([]any{}, args...), pageSize, (page-1)*pageSize)
	var rows []couponFlowRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(query, queryArgs...).Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	out := &ops.ListCouponFlowsReply{
		Items: make([]*ops.CouponFlowItem, 0, len(rows)),
		Total: uint64(total.Count),
	}
	for _, row := range rows {
		out.Items = append(out.Items, &ops.CouponFlowItem{
			Id: row.ID, CreatedAtUnixMillis: row.CreatedAt.UnixMilli(),
			UserCouponId: row.UserCouponID, CouponNo: row.CouponNo, CouponKind: row.CouponKind,
			CouponName: row.CouponName, UserId: row.UserID, Nickname: row.Nickname,
			EventType: row.EventType, DiscountFen: row.DiscountFen, OrderId: row.OrderID, Remark: row.Remark,
		})
	}
	return out, nil
}
