package logic

import (
	"context"
	"errors"
	"strings"
	"time"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type LockQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLockQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LockQuoteLogic {
	return &LockQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// LockQuote：quote OPEN→LOCKED、券/资格 AVAILABLE→LOCKED（幂等）。
func (l *LockQuoteLogic) LockQuote(in *marketing.LockQuoteReq) (*marketing.LockQuoteResp, error) {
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

	out := &marketing.LockQuoteResp{QuoteToken: token}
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
		out.UserId = q.UserID
		out.GrossFen = q.GrossFen
		out.BoxId = q.BoxID
		switch q.Status {
		case quoteStatusUsed:
			out.Status = quoteStatusName(quoteStatusUsed)
			out.NewLocked = false
			return nil
		case quoteStatusLocked:
			out.Status = quoteStatusName(quoteStatusLocked)
			out.NewLocked = false
			return nil
		case quoteStatusReleased, quoteStatusExpired:
			return status.Error(codes.FailedPrecondition, "quote is not lockable")
		case quoteStatusOpen:
		default:
			return status.Error(codes.FailedPrecondition, "unknown quote status")
		}
		if !q.ExpiresAt.After(time.Now()) {
			return status.Error(codes.FailedPrecondition, "quote has expired")
		}
		res := tx.Exec(`UPDATE quote_locks SET status=?, updated_at=NOW()
			WHERE tenant_id=? AND id=? AND status=?`, quoteStatusLocked, tenant, q.ID, quoteStatusOpen)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return status.Error(codes.Aborted, "quote status changed, retry")
		}
		if l.svcCtx.QuoteState != nil {
			if err := l.svcCtx.QuoteState.TransitionTx(l.ctx, tx, tenant, token,
				quoteStatusOpen, quoteStatusLocked, quoteStateBlob(q, quoteStatusLocked), "lock quote", "marketing"); err != nil {
				if errors.Is(err, store.ErrQuoteConflict) {
					return status.Error(codes.Aborted, "quote status changed, retry")
				}
				return err
			}
		}
		if q.CouponNo != "" {
			uc, err := loadUserCouponByNo(l.ctx, tx, tenant, q.UserID, q.CouponNo)
			if err != nil {
				return status.Error(codes.FailedPrecondition, "coupon not found")
			}
			res := tx.Exec(`UPDATE user_coupons SET status=?, locked_by=?, updated_at=NOW()
				WHERE tenant_id=? AND user_id=? AND coupon_no=? AND status=?`,
				userCouponStatusLocked, token, tenant, q.UserID, q.CouponNo, userCouponStatusAvailable)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return status.Error(codes.FailedPrecondition, "coupon is no longer available")
			}
			if l.svcCtx.QuoteState != nil {
				if err := l.svcCtx.QuoteState.TransitionCouponTx(l.ctx, tx, tenant, q.CouponNo,
					userCouponStatusAvailable, userCouponStatusLocked,
					userCouponStateBlob(q.CouponNo, userCouponStatusLocked), "lock coupon"); err != nil {
					if errors.Is(err, store.ErrQuoteConflict) {
						return status.Error(codes.Aborted, "coupon status changed, retry")
					}
					return err
				}
			}
			if err := writeCouponLedger(l.ctx, tx, tenant, uc, "LOCK", userCouponStatusAvailable, userCouponStatusLocked, token, "下单锁定"); err != nil {
				return err
			}
		}
		if q.EntitlementNo != "" {
			res := tx.Exec(`UPDATE campaign_box_entitlements SET status=?, locked_by=?, updated_at=NOW()
				WHERE tenant_id=? AND entitlement_no=? AND user_id=? AND box_id=? AND status=?`,
				campaignBoxEntitlementStatusLocked, token, tenant, q.EntitlementNo, q.UserID, q.BoxID,
				campaignBoxEntitlementStatusAvailable)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return status.Error(codes.FailedPrecondition, "entitlement is no longer available")
			}
			if l.svcCtx.QuoteState != nil {
				if err := l.svcCtx.QuoteState.TransitionEntitlementTx(l.ctx, tx, tenant, q.EntitlementNo,
					campaignBoxEntitlementStatusAvailable, campaignBoxEntitlementStatusLocked,
					entitlementStateBlob(q.EntitlementNo, campaignBoxEntitlementStatusLocked), "lock entitlement"); err != nil {
					if errors.Is(err, store.ErrQuoteConflict) {
						return status.Error(codes.Aborted, "entitlement status changed, retry")
					}
					return err
				}
			}
		}
		out.Status = quoteStatusName(quoteStatusLocked)
		out.NewLocked = true
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
