package logic

import (
	"context"
	"errors"
	"fmt"
	"time"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type GrantCouponsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGrantCouponsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GrantCouponsLogic {
	return &GrantCouponsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GrantCouponsLogic) GrantCoupons(in *marketing.GrantCouponsRequest) (*marketing.GrantCouponsReply, error) {
	tenant := couponConsoleTenant(l.ctx, in.TenantId)
	if in.UserId == 0 || in.TemplateId == 0 {
		return nil, status.Error(codes.InvalidArgument, "userId/templateId required")
	}
	if in.Count == 0 || in.Count > maxGrantCoupons {
		return nil, status.Errorf(codes.InvalidArgument, "count must be 1..%d", maxGrantCoupons)
	}
	if in.CustomAmountMinor < 0 {
		return nil, status.Error(codes.InvalidArgument, "customAmountMinor cannot be negative")
	}
	requestID := in.RequestId
	if requestID == "" {
		requestID = uuid.NewString()
	}
	var tpl couponTemplateVersionRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT * FROM coupon_template_versions
		WHERE tenant_id=? AND template_id=? ORDER BY version DESC LIMIT 1`, tenant, in.TemplateId).Scan(&tpl).Error; err != nil {
		return nil, err
	}
	if tpl.ID == 0 {
		return nil, status.Error(codes.NotFound, "coupon template not found")
	}
	tplProto := tpl.toProto(tenant)
	if err := checkCouponCustomAmount(tplProto, in.CustomAmountMinor); err != nil {
		return nil, status.Error(codes.InvalidArgument, err.Error())
	}
	prefix := fmt.Sprintf("uc_%s#", requestID)
	existing, err := l.loadGrantedByPrefix(tenant, in.UserId, prefix)
	if err != nil {
		return nil, err
	}
	if len(existing) > 0 {
		if len(existing) != int(in.Count) {
			return nil, status.Error(codes.Aborted, "requestId 已存在且发券数量不同")
		}
		return couponsReplyOf(in, existing, uint64(tpl.Version), tenant), nil
	}

	operatorType := "SYSTEM"
	if in.Source == marketing.CouponGrantSource_COUPON_GRANT_SOURCE_CONSOLE {
		operatorType = "ADMIN"
	}
	var rows []userCouponGrantRow
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if in.PoolEntryId > 0 {
			pool, err := lockCouponPoolEntry(tx, tenant, in.PoolEntryId)
			if err != nil {
				if errors.Is(err, gorm.ErrRecordNotFound) {
					return status.Error(codes.NotFound, "coupon pool entry not found")
				}
				return err
			}
			if uint64(pool.TemplateID) != in.TemplateId {
				return status.Error(codes.InvalidArgument, "券池记录与模板不匹配")
			}
			if pool.Enabled != 1 {
				return status.Error(codes.FailedPrecondition, "券池已停用")
			}
			if !in.IgnoreStartAt && pool.StartAt > 0 && time.Now().UnixMilli() < pool.StartAt {
				return status.Error(codes.FailedPrecondition, "券池尚未生效")
			}
			if int64(pool.RemainingCount) < int64(in.Count) {
				return status.Errorf(codes.ResourceExhausted, "券池库存不足：剩余 %d，需要 %d", pool.RemainingCount, in.Count)
			}
			after := pool.RemainingCount - int32(in.Count)
			if err := tx.Exec(`UPDATE coupon_pool_entries SET remaining_count=?, updated_at=NOW()
				WHERE tenant_id=? AND id=?`, after, tenant, pool.ID).Error; err != nil {
				return err
			}
			if err := tx.Exec(`INSERT INTO coupon_ledger
				(entry_id, user_coupon_id, user_id, event_type, delta, before_count, after_count,
				 before_status, after_status, operator_type, operator_id, order_id, remark, created_at, tenant_id)
				VALUES (?, 0, ?, 'GRANT', ?, ?, ?, ?, ?, ?, 0, ?, '发券', NOW(), ?)`,
				pool.ID, in.UserId, -int32(in.Count), pool.RemainingCount, after,
				couponLedgerStatusNone, couponLedgerStatusNone, operatorType, requestID, tenant).Error; err != nil {
				return err
			}
		}
		var expiresAt *time.Time
		if tplProto.ValidityDays > 0 {
			value := time.Now().Add(time.Duration(tplProto.ValidityDays) * 24 * time.Hour)
			expiresAt = &value
		}
		templateNo := consoleTemplateNo(in.TemplateId)
		for i := uint32(0); i < in.Count; i++ {
			couponNo := fmt.Sprintf("uc_%s#%d", requestID, i)
			res := tx.Exec(`INSERT INTO user_coupons
				(tenant_id, coupon_no, user_id, template_no, pool_entry_id, custom_amount_minor,
				 status, expires_at, created_at, updated_at)
				VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW())`,
				tenant, couponNo, in.UserId, templateNo, in.PoolEntryId, in.CustomAmountMinor,
				userCouponStatusAvailable, expiresAt)
			if res.Error != nil {
				return res.Error
			}
			var inserted struct {
				ID int64 `gorm:"column:id"`
			}
			if err := tx.Raw(`SELECT LAST_INSERT_ID() AS id`).Scan(&inserted).Error; err != nil {
				return err
			}
			rows = append(rows, userCouponGrantRow{
				ID: inserted.ID, CouponNo: couponNo, UserID: int64(in.UserId),
				TemplateNo: templateNo, PoolEntryID: int64(in.PoolEntryId),
				CustomAmountMinor: in.CustomAmountMinor, Status: userCouponStatusAvailable, ExpiresAt: expiresAt,
			})
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return couponsReplyOf(in, rows, uint64(tpl.Version), tenant), nil
}

func (l *GrantCouponsLogic) loadGrantedByPrefix(tenant, userID uint64, prefix string) ([]userCouponGrantRow, error) {
	var rows []userCouponGrantRow
	err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, coupon_no, user_id, template_no, pool_entry_id,
		custom_amount_minor, status, expires_at FROM user_coupons
		WHERE tenant_id=? AND user_id=? AND coupon_no LIKE ?
		ORDER BY coupon_no ASC`, tenant, userID, prefix+"%").Scan(&rows).Error
	return rows, err
}

func couponsReplyOf(req *marketing.GrantCouponsRequest, rows []userCouponGrantRow, templateVersion, tenant uint64) *marketing.GrantCouponsReply {
	out := &marketing.GrantCouponsReply{Coupons: make([]*marketing.UserCoupon, 0, len(rows))}
	for i := range rows {
		row := &rows[i]
		var expires int64
		if row.ExpiresAt != nil {
			expires = row.ExpiresAt.UnixMilli()
		}
		out.Coupons = append(out.Coupons, &marketing.UserCoupon{
			Id: uint64(row.ID), TenantId: tenant, UserId: uint64(row.UserID),
			TemplateId: req.TemplateId, TemplateVersion: templateVersion,
			Status:            marketing.UserCouponStatus_USER_COUPON_STATUS_AVAILABLE,
			CustomAmountMinor: row.CustomAmountMinor, ExpiresAtUnixMillis: expires,
			Source: req.Source, SourceId: row.CouponNo,
		})
	}
	return out
}
