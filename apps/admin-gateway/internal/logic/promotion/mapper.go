package promotion

import (
	"strconv"
	"strings"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"
)

func toCouponTemplate(tpl *marketing.CouponTemplate) types.CouponTemplate {
	if tpl == nil {
		return types.CouponTemplate{}
	}
	return types.CouponTemplate{
		TemplateId: tpl.TemplateId, Version: tpl.Version, TenantId: tpl.TenantId,
		Status: tpl.Status.String(), Kind: tpl.Kind.String(),
		AmountMinor: tpl.AmountMinor, MinGrossMinor: tpl.MinGrossMinor, Currency: tpl.Currency,
		Funder: tpl.Funder.String(), Scene: tpl.Scene.String(), PercentBps: tpl.PercentBps,
		MinUnitPriceMinor: tpl.MinUnitPriceMinor, MaxUnitPriceMinor: tpl.MaxUnitPriceMinor,
		MinItemCount: tpl.MinItemCount, MaxItemCount: tpl.MaxItemCount,
		TargetBusinessKey: tpl.TargetBusinessKey, ValidityDays: tpl.ValidityDays,
		Name: tpl.Name, Description: tpl.Description, NaturalDay: tpl.NaturalDay, Enabled: tpl.Enabled,
	}
}

func parseCouponKind(value string) marketing.CouponTemplateKind {
	switch strings.TrimSpace(value) {
	case "COUPON_TEMPLATE_KIND_FIXED_MINOR", "1":
		return marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_FIXED_MINOR
	case "COUPON_TEMPLATE_KIND_PERCENT_BPS", "2":
		return marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_PERCENT_BPS
	case "COUPON_TEMPLATE_KIND_FREE", "3":
		return marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_FREE
	case "COUPON_TEMPLATE_KIND_CUSTOM_MINOR", "4":
		return marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_CUSTOM_MINOR
	default:
		if number, err := strconv.Atoi(value); err == nil {
			return marketing.CouponTemplateKind(number)
		}
		return marketing.CouponTemplateKind_COUPON_TEMPLATE_KIND_UNSPECIFIED
	}
}

func parseDiscountFunder(value string) marketing.DiscountFunder {
	switch strings.TrimSpace(value) {
	case "DISCOUNT_FUNDER_MERCHANT", "2":
		return marketing.DiscountFunder_DISCOUNT_FUNDER_MERCHANT
	case "DISCOUNT_FUNDER_PLATFORM", "1":
		return marketing.DiscountFunder_DISCOUNT_FUNDER_PLATFORM
	default:
		return marketing.DiscountFunder_DISCOUNT_FUNDER_PLATFORM
	}
}

func parseCheckoutScene(value string) marketing.CheckoutScene {
	switch strings.TrimSpace(value) {
	case "CHECKOUT_SCENE_MEMORY_MATCH_PURCHASE", "2":
		return marketing.CheckoutScene_CHECKOUT_SCENE_MEMORY_MATCH_PURCHASE
	case "CHECKOUT_SCENE_GACHA_DRAW", "1":
		return marketing.CheckoutScene_CHECKOUT_SCENE_GACHA_DRAW
	default:
		if number, err := strconv.Atoi(value); err == nil {
			return marketing.CheckoutScene(number)
		}
		return marketing.CheckoutScene_CHECKOUT_SCENE_UNSPECIFIED
	}
}

func toCouponPoolEntry(entry *marketing.CouponPoolEntry) types.CouponPoolEntry {
	if entry == nil {
		return types.CouponPoolEntry{}
	}
	return types.CouponPoolEntry{
		Id: entry.Id, TemplateId: entry.TemplateId, TemplateName: entry.TemplateName,
		Count: entry.Count, DrawCount: entry.DrawCount, StartAtUnixMillis: entry.StartAtUnixMillis,
		Enabled: entry.Enabled, CreatedAtUnixMillis: entry.CreatedAtUnixMillis,
		UpdatedAtUnixMillis: entry.UpdatedAtUnixMillis, RemainingCount: entry.RemainingCount,
	}
}

func toCouponLedgerEntry(entry *marketing.CouponLedgerEntry) types.CouponLedgerEntry {
	return types.CouponLedgerEntry{
		Id: entry.Id, EntryId: entry.EntryId, UserCouponId: entry.UserCouponId, UserId: entry.UserId,
		EventType: entry.EventType, Delta: entry.Delta, BeforeCount: entry.BeforeCount, AfterCount: entry.AfterCount,
		BeforeStatus: entry.BeforeStatus, AfterStatus: entry.AfterStatus, OperatorType: entry.OperatorType,
		OperatorId: entry.OperatorId, OrderId: entry.OrderId, Remark: entry.Remark,
		CreatedAtUnixMillis: entry.CreatedAtUnixMillis,
	}
}

func toUserCoupon(coupon *marketing.UserCoupon) types.UserCoupon {
	return types.UserCoupon{
		Id: coupon.Id, TenantId: coupon.TenantId, UserId: coupon.UserId, TemplateId: coupon.TemplateId,
		TemplateVersion: coupon.TemplateVersion, Status: coupon.Status.String(),
		CustomAmountMinor: coupon.CustomAmountMinor, ExpiresAtUnixMillis: coupon.ExpiresAtUnixMillis,
		SourceId: coupon.SourceId,
	}
}
