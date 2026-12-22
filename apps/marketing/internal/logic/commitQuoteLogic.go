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

type CommitQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCommitQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommitQuoteLogic {
	return &CommitQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CommitQuote：quote LOCKED→USED（幂等）。
func (l *CommitQuoteLogic) CommitQuote(in *marketing.CommitQuoteReq) (*marketing.CommitQuoteResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	token := strings.TrimSpace(in.QuoteToken)
	if token == "" {
		return nil, status.Error(codes.InvalidArgument, "quote_token is required")
	}
	out := &marketing.CommitQuoteResp{QuoteToken: token}
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		q, err := loadQuote(l.ctx, tx, tenant, token, true)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return status.Error(codes.NotFound, "quote not found")
			}
			return err
		}
		switch q.Status {
		case quoteStatusUsed:
			out.Status = quoteStatusName(quoteStatusUsed)
			return nil
		case quoteStatusLocked:
		default:
			return status.Error(codes.FailedPrecondition, "quote must be locked before commit")
		}
		res := tx.Exec(`UPDATE quote_locks SET status=?, updated_at=NOW()
			WHERE tenant_id=? AND id=? AND status=?`, quoteStatusUsed, tenant, q.ID, quoteStatusLocked)
		if res.Error != nil {
			return res.Error
		}
		if res.RowsAffected == 0 {
			return status.Error(codes.Aborted, "quote status changed, retry")
		}
		if l.svcCtx.QuoteState != nil {
			if err := l.svcCtx.QuoteState.TransitionTx(l.ctx, tx, tenant, token,
				quoteStatusLocked, quoteStatusUsed, quoteStateBlob(q, quoteStatusUsed), "commit quote", "marketing"); err != nil {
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
			res := tx.Exec(`UPDATE user_coupons SET status=?, locked_by='', updated_at=NOW()
				WHERE tenant_id=? AND user_id=? AND coupon_no=? AND status=? AND locked_by=?`,
				userCouponStatusUsed, tenant, q.UserID, q.CouponNo, userCouponStatusLocked, token)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return status.Error(codes.FailedPrecondition, "coupon is not locked by this quote")
			}
			if l.svcCtx.QuoteState != nil {
				if err := l.svcCtx.QuoteState.TransitionCouponTx(l.ctx, tx, tenant, q.CouponNo,
					userCouponStatusLocked, userCouponStatusUsed,
					userCouponStateBlob(q.CouponNo, userCouponStatusUsed), "use coupon"); err != nil {
					if errors.Is(err, store.ErrQuoteConflict) {
						return status.Error(codes.Aborted, "coupon status changed, retry")
					}
					return err
				}
			}
			if err := writeCouponLedger(l.ctx, tx, tenant, uc, "USE", userCouponStatusLocked, userCouponStatusUsed, token, "订单核销"); err != nil {
				return err
			}
		}
		if q.EntitlementNo != "" {
			res := tx.Exec(`UPDATE campaign_box_entitlements SET status=?, locked_by='', updated_at=NOW()
				WHERE tenant_id=? AND entitlement_no=? AND user_id=? AND box_id=? AND status=? AND locked_by=?`,
				campaignBoxEntitlementStatusUsed, tenant, q.EntitlementNo, q.UserID, q.BoxID,
				campaignBoxEntitlementStatusLocked, token)
			if res.Error != nil {
				return res.Error
			}
			if res.RowsAffected == 0 {
				return status.Error(codes.FailedPrecondition, "entitlement is not locked by this quote")
			}
			if l.svcCtx.QuoteState != nil {
				if err := l.svcCtx.QuoteState.TransitionEntitlementTx(l.ctx, tx, tenant, q.EntitlementNo,
					campaignBoxEntitlementStatusLocked, campaignBoxEntitlementStatusUsed,
					entitlementStateBlob(q.EntitlementNo, campaignBoxEntitlementStatusUsed), "use entitlement"); err != nil {
					if errors.Is(err, store.ErrQuoteConflict) {
						return status.Error(codes.Aborted, "entitlement status changed, retry")
					}
					return err
				}
			}
		}
		out.Status = quoteStatusName(quoteStatusUsed)
		return nil
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}
