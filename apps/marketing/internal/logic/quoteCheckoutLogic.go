package logic

import (
	"context"
	"errors"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type QuoteCheckoutLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewQuoteCheckoutLogic(ctx context.Context, svcCtx *svc.ServiceContext) *QuoteCheckoutLogic {
	return &QuoteCheckoutLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// QuoteCheckout 报价试算：券/积分抵扣/活动宝箱资格全抵计算 + 落 OPEN 报价锁（幂等 uk request_id：撞键读回原报价）。
func (l *QuoteCheckoutLogic) QuoteCheckout(in *marketing.QuoteCheckoutReq) (*marketing.QuoteCheckoutResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(in.RequestId)
	if requestID == "" || len(requestID) > 64 {
		return nil, status.Error(codes.InvalidArgument, "request_id is required (1..64)")
	}
	if in.UserId <= 0 || in.BoxId <= 0 || in.GrossFen <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id, box_id and gross_fen are required")
	}
	entitlementNo := strings.TrimSpace(in.EntitlementNo)
	if in.UserCouponId > 0 && in.UseLoyaltyOffset {
		return nil, status.Error(codes.InvalidArgument, "coupon and loyalty offset are mutually exclusive")
	}
	if entitlementNo != "" && (in.UserCouponId > 0 || in.UseLoyaltyOffset) {
		return nil, status.Error(codes.InvalidArgument, "entitlement is mutually exclusive with coupon/loyalty")
	}

	existing, err := loadQuoteByRequest(l.ctx, l.svcCtx.DB, tenant, requestID)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, status.Error(codes.Internal, err.Error())
	}
	if existing != nil {
		if existing.UserID != in.UserId || existing.BoxID != in.BoxId || existing.GrossFen != in.GrossFen {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with different quote parameters")
		}
		if existing.UseLoyaltyOffset != in.UseLoyaltyOffset {
			return nil, status.Error(codes.FailedPrecondition, "request_id already used with a different loyalty offset")
		}
		if existing.Status != quoteStatusUsed {
			if in.UserCouponId > 0 {
				uc, _, err := loadUserCoupon(l.ctx, l.svcCtx.DB, tenant, in.UserId, in.UserCouponId)
				if err != nil || uc.CouponNo != existing.CouponNo {
					return nil, status.Error(codes.FailedPrecondition, "request_id already used with a different coupon")
				}
			} else if existing.CouponNo != "" {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with a coupon")
			}
			if entitlementNo != existing.EntitlementNo {
				return nil, status.Error(codes.FailedPrecondition, "request_id already used with a different entitlement")
			}
		}
		if existing.Status == quoteStatusLocked || existing.Status == quoteStatusUsed ||
			(existing.Status == quoteStatusOpen && existing.ExpiresAt.After(time.Now())) {
			balance, rate, ratioBps := l.loyaltyDisplay(tenant, in.UserId)
			return toQuoteCheckoutResp(existing, balance, rate, existing.GrossFen*ratioBps/10000), nil
		}
	}

	var couponNo string
	var couponDiscount int64
	if in.UserCouponId > 0 {
		uc, tpl, err := loadUserCoupon(l.ctx, l.svcCtx.DB, tenant, in.UserId, in.UserCouponId)
		if err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, status.Error(codes.NotFound, "coupon not found")
			}
			return nil, status.Error(codes.Internal, err.Error())
		}
		if uc.Status != userCouponStatusAvailable {
			return nil, status.Error(codes.FailedPrecondition, "coupon is not available")
		}
		if uc.ExpiresAt != nil && !uc.ExpiresAt.After(time.Now()) {
			return nil, status.Error(codes.FailedPrecondition, "coupon has expired")
		}
		if tpl.Status != couponTemplateStatusPublished {
			return nil, status.Error(codes.FailedPrecondition, "coupon template is not available")
		}
		if in.GrossFen < tpl.MinGross {
			return nil, status.Error(codes.FailedPrecondition, "order amount does not meet coupon threshold")
		}
		couponDiscount, err = couponDiscountFen(in.GrossFen, tpl.Kind, tpl.Value, uc.CustomAmountMinor)
		if err != nil {
			return nil, status.Error(codes.FailedPrecondition, err.Error())
		}
		couponNo = uc.CouponNo
	}

	if entitlementNo != "" {
		var ent entitlementRow
		res := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT id, entitlement_no, user_id, box_id, status, locked_by
			FROM campaign_box_entitlements WHERE tenant_id=? AND entitlement_no=?`, tenant, entitlementNo).Scan(&ent)
		if res.Error != nil {
			return nil, status.Error(codes.Internal, res.Error.Error())
		}
		if res.RowsAffected == 0 || ent.ID == 0 {
			return nil, status.Error(codes.NotFound, "entitlement not found")
		}
		if ent.UserID != in.UserId || ent.BoxID != in.BoxId {
			return nil, status.Error(codes.FailedPrecondition, "entitlement does not belong to this user/box")
		}
		if ent.Status != campaignBoxEntitlementStatusAvailable {
			return nil, status.Error(codes.FailedPrecondition, "entitlement is not available")
		}
		couponDiscount = in.GrossFen
		couponNo = ""
	}

	balance, pointsPerYuan, maxRatioBps := l.loyaltyDisplay(tenant, in.UserId)
	maxLoyaltyFen := in.GrossFen * maxRatioBps / 10000
	var loyaltyPoints, loyaltyFen int64
	if in.UseLoyaltyOffset && pointsPerYuan > 0 && balance > 0 {
		remaining := in.GrossFen - couponDiscount
		if remaining < 0 {
			remaining = 0
		}
		maxPointsByCap := maxLoyaltyFen * pointsPerYuan / 100
		maxPointsByRemaining := remaining * pointsPerYuan / 100
		loyaltyPoints = minInt64(balance, minInt64(maxPointsByCap, maxPointsByRemaining))
		if loyaltyPoints < 0 {
			loyaltyPoints = 0
		}
		loyaltyFen = loyaltyPoints * 100 / pointsPerYuan
		if loyaltyFen > remaining {
			loyaltyFen = remaining
			loyaltyPoints = loyaltyFen * pointsPerYuan / 100
		}
	}
	cashFen := in.GrossFen - couponDiscount - loyaltyFen
	if cashFen < 0 {
		cashFen = 0
	}
	payableFen := cashFen + loyaltyFen
	token := quoteToken(requestID)
	expiresAt := time.Now().Add(quoteTTL)

	blob := store.QuoteBlob(token, requestID, in.UserId, in.BoxId, in.GrossFen, payableFen, cashFen, quoteStatusOpen)
	if err := l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		if existing != nil {
			if err := tx.Exec(`UPDATE quote_locks
				SET gross_fen=?, coupon_no=?, coupon_discount_fen=?, entitlement_no=?,
				    use_loyalty_offset=?, loyalty_points_debit=?, loyalty_fen=?, payable_fen=?, cash_fen=?,
				    status=?, expires_at=?, updated_at=NOW()
				WHERE tenant_id=? AND id=?`,
				in.GrossFen, couponNo, couponDiscount, entitlementNo,
				in.UseLoyaltyOffset, loyaltyPoints, loyaltyFen, payableFen, cashFen,
				quoteStatusOpen, expiresAt, tenant, existing.ID).Error; err != nil {
				return err
			}
			if l.svcCtx.QuoteState != nil {
				if err := l.svcCtx.QuoteState.TransitionTx(l.ctx, tx, tenant, token,
					existing.Status, quoteStatusOpen, blob, "quote recheckout", "marketing"); err != nil {
					if errors.Is(err, store.ErrQuoteConflict) {
						return status.Error(codes.Aborted, "quote status changed, retry")
					}
					return err
				}
			}
			return nil
		}
		if err := tx.Exec(`INSERT INTO quote_locks
			(quote_token, request_id, user_id, box_id, gross_fen, coupon_no, coupon_discount_fen,
			 entitlement_no, use_loyalty_offset, loyalty_points_debit, loyalty_fen, payable_fen, cash_fen,
			 status, expires_at, created_at, updated_at, tenant_id)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW(), NOW(), ?)
			ON DUPLICATE KEY UPDATE id=id`,
			token, requestID, in.UserId, in.BoxId, in.GrossFen, couponNo, couponDiscount,
			entitlementNo, in.UseLoyaltyOffset, loyaltyPoints, loyaltyFen, payableFen, cashFen,
			quoteStatusOpen, expiresAt, tenant).Error; err != nil {
			return err
		}
		if l.svcCtx.QuoteState != nil {
			if err := l.svcCtx.QuoteState.EnsureTx(l.ctx, tx, tenant, token, quoteStatusOpen, blob); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		if _, ok := status.FromError(err); ok {
			return nil, err
		}
		return nil, status.Error(codes.Internal, err.Error())
	}

	row, err := loadQuote(l.ctx, l.svcCtx.DB, tenant, token, false)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return toQuoteCheckoutResp(row, balance, pointsPerYuan, maxLoyaltyFen), nil
}

// loyaltyDisplay 返回积分余额、每元消耗积分、订单最高可抵金额配置。
// 余额查询失败不阻断不用积分抵扣的报价，只记录日志。
func (l *QuoteCheckoutLogic) loyaltyDisplay(tenant, userID int64) (balance, pointsPerYuan, maxRatioBps int64) {
	pointsPerYuan, maxRatioBps, err := loadLoyaltyConfig(l.ctx, l.svcCtx, tenant)
	if err != nil {
		l.Logger.Errorf("load loyalty config tenant=%d: %v", tenant, err)
		pointsPerYuan, maxRatioBps = 10, 7000
	}
	resp, err := l.svcCtx.Assets.GetWallet(l.ctx, &assets.GetWalletRequest{
		UserId: userID, WalletKind: assets.WalletKind_WALLET_KIND_FORTUNE,
	})
	if err != nil {
		l.Logger.Errorf("load points wallet user=%d: %v", userID, err)
		return 0, pointsPerYuan, maxRatioBps
	}
	if resp.Wallet != nil {
		balance = resp.Wallet.AvailableFen
	}
	return balance, pointsPerYuan, maxRatioBps
}

func minInt64(a, b int64) int64 {
	if a < b {
		return a
	}
	return b
}
