package logic

import (
	"context"
	"errors"
	"strings"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type ReleaseQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReleaseQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReleaseQuoteLogic {
	return &ReleaseQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ReleaseQuote：quote LOCKED→RELEASED、券/资格 LOCKED→AVAILABLE（USED 不回退）。
func (l *ReleaseQuoteLogic) ReleaseQuote(in *marketing.ReleaseQuoteReq) (*marketing.ReleaseQuoteResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(in.RequestId)
	token := strings.TrimSpace(in.QuoteToken)
	if token == "" {
		if requestID == "" || len(requestID) > 64 {
			return nil, status.Error(codes.InvalidArgument, "quote_token or request_id is required")
		}
		token = quoteToken(requestID)
	}

	out := &marketing.ReleaseQuoteResp{QuoteToken: token}
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		q, err := loadQuote(l.ctx, tx, tenant, token, true)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return status.Error(codes.NotFound, "quote not found")
			}
			return err
		}
		if requestID != "" && q.RequestID != requestID {
			return status.Error(codes.FailedPrecondition, "quote does not belong to this request")
		}
		switch q.Status {
		case quoteStatusUsed:
			out.Status = quoteStatusName(quoteStatusUsed)
			return nil
		case quoteStatusReleased:
			out.Status = quoteStatusName(quoteStatusReleased)
			return nil
		case quoteStatusExpired:
			out.Status = quoteStatusName(quoteStatusExpired)
			return l.restoreQuoteLocks(tx, tenant, q, token)
		case quoteStatusOpen, quoteStatusLocked:
		default:
			return status.Error(codes.FailedPrecondition, "unknown quote status")
		}
		if err := tx.Exec(`UPDATE quote_locks SET status=?, updated_at=NOW()
			WHERE tenant_id=? AND id=?`, quoteStatusReleased, tenant, q.ID).Error; err != nil {
			return err
		}
		if l.svcCtx.QuoteState != nil {
			if err := l.svcCtx.QuoteState.TransitionTx(l.ctx, tx, tenant, token,
				q.Status, quoteStatusReleased, quoteStateBlob(q, quoteStatusReleased), "release quote", "marketing"); err != nil {
				if errors.Is(err, store.ErrQuoteConflict) {
					return status.Error(codes.Aborted, "quote status changed, retry")
				}
				return err
			}
		}
		if err := l.restoreQuoteLocks(tx, tenant, q, token); err != nil {
			return err
		}
		out.Status = quoteStatusName(quoteStatusReleased)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (l *ReleaseQuoteLogic) restoreQuoteLocks(tx *gorm.DB, tenant int64, q *quoteRow, token string) error {
	if q.CouponNo != "" {
		uc, err := loadUserCouponByNo(l.ctx, tx, tenant, q.UserID, q.CouponNo)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if uc != nil {
			res := tx.Exec(`UPDATE user_coupons SET status=?, locked_by='', updated_at=NOW()
				WHERE tenant_id=? AND user_id=? AND coupon_no=? AND status=? AND locked_by=?`,
				userCouponStatusAvailable, tenant, q.UserID, q.CouponNo, userCouponStatusLocked, token)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 1 {
				if l.svcCtx.QuoteState != nil {
					if err := l.svcCtx.QuoteState.TransitionCouponTx(l.ctx, tx, tenant, q.CouponNo,
						userCouponStatusLocked, userCouponStatusAvailable,
						userCouponStateBlob(q.CouponNo, userCouponStatusAvailable), "release coupon"); err != nil {
						if errors.Is(err, store.ErrQuoteConflict) {
							return status.Error(codes.Aborted, "coupon status changed, retry")
						}
						return err
					}
				}
				if err := writeCouponLedger(l.ctx, tx, tenant, uc, "RELEASE", userCouponStatusLocked, userCouponStatusAvailable, token, "订单释放"); err != nil {
					return err
				}
			}
		}
	}
	if q.EntitlementNo != "" {
		res := tx.Exec(`UPDATE campaign_box_entitlements SET status=?, locked_by='', updated_at=NOW()
			WHERE tenant_id=? AND entitlement_no=? AND user_id=? AND box_id=? AND status=? AND locked_by=?`,
			campaignBoxEntitlementStatusAvailable, tenant, q.EntitlementNo, q.UserID, q.BoxID,
			campaignBoxEntitlementStatusLocked, token)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 1 && l.svcCtx.QuoteState != nil {
			if err := l.svcCtx.QuoteState.TransitionEntitlementTx(l.ctx, tx, tenant, q.EntitlementNo,
				campaignBoxEntitlementStatusLocked, campaignBoxEntitlementStatusAvailable,
				entitlementStateBlob(q.EntitlementNo, campaignBoxEntitlementStatusAvailable), "release entitlement"); err != nil {
				if errors.Is(err, store.ErrQuoteConflict) {
					return status.Error(codes.Aborted, "entitlement status changed, retry")
				}
				return err
			}
		}
	}
	return nil
}
