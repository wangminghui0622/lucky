package logic

import (
	"time"

	"lucky/apps/ops/ops"
)

type rechargeOrderRow struct {
	ID                uint64     `gorm:"column:id"`
	OrderNo           string     `gorm:"column:order_no"`
	UserID            uint64     `gorm:"column:user_id"`
	Nickname          string     `gorm:"column:nickname"`
	AmountFen         int64      `gorm:"column:amount_fen"`
	CreditedFen       int64      `gorm:"column:credited_fen"`
	DiscountFen       int64      `gorm:"column:discount_fen"`
	Platform          string     `gorm:"column:platform"`
	Status            int32      `gorm:"column:status"`
	RechargeType      string     `gorm:"column:recharge_type"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	CompletedAt       *time.Time `gorm:"column:completed_at"`
	RefundedAt        *time.Time `gorm:"column:refunded_at"`
	RefundAmountFen   int64      `gorm:"column:refund_amount_fen"`
	RefundOrderNo     string     `gorm:"column:refund_order_no"`
	PayPlatformOrder  string     `gorm:"column:pay_platform_order_id"`
	PayPlatformOpenID string     `gorm:"column:pay_platform_openid"`
	ErrorMessage      string     `gorm:"column:error_message"`
}

func (r *rechargeOrderRow) toProto() *ops.RechargeOrder {
	out := &ops.RechargeOrder{
		Id: r.ID, OrderNo: r.OrderNo, UserId: r.UserID, Nickname: r.Nickname,
		AmountFen: r.AmountFen, CreditedFen: r.CreditedFen, DiscountFen: r.DiscountFen,
		Platform: r.Platform, Status: r.Status, RechargeType: r.RechargeType,
		CreatedAtUnixMillis: r.CreatedAt.UnixMilli(), RefundAmountFen: r.RefundAmountFen,
		RefundOrderNo: r.RefundOrderNo, PayPlatformOrderId: r.PayPlatformOrder,
		PayPlatformOpenid: r.PayPlatformOpenID, ErrorMessage: r.ErrorMessage,
	}
	if r.CompletedAt != nil {
		out.CompletedAtUnixMillis = r.CompletedAt.UnixMilli()
	}
	if r.RefundedAt != nil {
		out.RefundedAtUnixMillis = r.RefundedAt.UnixMilli()
	}
	return out
}

type refundOrderRow struct {
	ID                uint64     `gorm:"column:id"`
	OrderNo           string     `gorm:"column:order_no"`
	BusinessType      string     `gorm:"column:business_type"`
	UserID            uint64     `gorm:"column:user_id"`
	Nickname          string     `gorm:"column:nickname"`
	RealName          string     `gorm:"column:real_name"`
	AlipayAccount     string     `gorm:"column:alipay_account"`
	AmountFen         int64      `gorm:"column:amount_fen"`
	Status            int32      `gorm:"column:status"`
	CreatedAt         time.Time  `gorm:"column:created_at"`
	CompletedAt       *time.Time `gorm:"column:completed_at"`
	ThirdPartyOrderID string     `gorm:"column:third_party_order_id"`
	RefundMerchantID  string     `gorm:"column:refund_merchant_id"`
	Auditor           string     `gorm:"column:auditor"`
	FinanceAuditor    string     `gorm:"column:finance_auditor"`
	AuditRemark       string     `gorm:"column:audit_remark"`
	ApplyReason       string     `gorm:"column:apply_reason"`
	ErrorMessage      string     `gorm:"column:error_message"`
	Source            string     `gorm:"column:source"`
	AutoApproved      int32      `gorm:"column:auto_approved"`
	AutoApprovedAt    *time.Time `gorm:"column:auto_approved_at"`
	AutoApproveAt     *time.Time `gorm:"column:auto_approve_at"`
	AutoMode          string     `gorm:"column:auto_mode"`
	WalletState       int32      `gorm:"column:wallet_state"`
	WalletClawback    int32      `gorm:"column:wallet_clawback"`
	AttemptNo         int32      `gorm:"column:attempt_no"`
}

func (r *refundOrderRow) toProto() *ops.RefundOrder {
	source := normalizeRefundSource(r.Source)
	out := &ops.RefundOrder{
		Id: r.ID, OrderNo: r.OrderNo, UserId: r.UserID, Nickname: r.Nickname,
		RealName: r.RealName, AlipayAccount: r.AlipayAccount, AmountFen: r.AmountFen,
		Status: r.Status, CreatedAtUnixMillis: r.CreatedAt.UnixMilli(),
		ThirdPartyOrderId: r.ThirdPartyOrderID, RefundMerchantId: r.RefundMerchantID,
		Auditor: r.Auditor, FinanceAuditor: r.FinanceAuditor, AuditRemark: r.AuditRemark,
		ErrorMessage: r.ErrorMessage,
		Source:       source, SourceText: refundSourceText(source),
		ApplyReason: r.ApplyReason, AutoApproved: r.AutoApproved != 0,
		AutoMode: r.AutoMode, AutoModeText: refundAutoModeText(r.AutoMode),
		BusinessType: r.BusinessType, BusinessTypeText: refundBusinessTypeText(r.BusinessType),
		WalletState: r.WalletState, WalletClawback: r.WalletClawback != 0,
	}
	if r.CompletedAt != nil {
		out.CompletedAtUnixMillis = r.CompletedAt.UnixMilli()
	}
	if r.AutoApprovedAt != nil {
		out.AutoApprovedAtUnixMillis = r.AutoApprovedAt.UnixMilli()
	}
	if r.AutoApproveAt != nil {
		out.AutoApproveAtUnixMillis = r.AutoApproveAt.UnixMilli()
	}
	return out
}

type shipmentOrderRow struct {
	ID               uint64     `gorm:"column:id"`
	OrderNo          string     `gorm:"column:order_no"`
	UserID           uint64     `gorm:"column:user_id"`
	ReservationID    uint64     `gorm:"column:reservation_id"`
	Status           int32      `gorm:"column:status"`
	CreatedAt        time.Time  `gorm:"column:created_at"`
	PaidAt           *time.Time `gorm:"column:paid_at"`
	SubmittedDays    int64      `gorm:"column:submitted_days"`
	ShippedAt        *time.Time `gorm:"column:shipped_at"`
	CompletedAt      *time.Time `gorm:"column:completed_at"`
	ClosedAt         *time.Time `gorm:"column:closed_at"`
	ClosedBy         string     `gorm:"column:closed_by"`
	CloseReason      string     `gorm:"column:close_reason"`
	AssetsReleased   int32      `gorm:"column:assets_released"`
	Remark           string     `gorm:"column:remark"`
	ReceiverName     string     `gorm:"column:receiver_name"`
	ReceiverPhone    string     `gorm:"column:receiver_phone"`
	ReceiverAddress  string     `gorm:"column:receiver_address"`
	LogisticsCompany string     `gorm:"column:logistics_company"`
	TrackingNo       string     `gorm:"column:tracking_no"`
}

type shipmentItemRow struct {
	ID              uint64    `gorm:"column:id"`
	WarehouseItemID uint64    `gorm:"column:warehouse_item_id"`
	BoxID           uint64    `gorm:"column:box_id"`
	ItemName        string    `gorm:"column:item_name"`
	ImageURL        string    `gorm:"column:image_url"`
	Quantity        uint32    `gorm:"column:quantity"`
	CreatedAt       time.Time `gorm:"column:created_at"`
}

type smsRecordRow struct {
	ID           uint64     `gorm:"column:id"`
	UserID       uint64     `gorm:"column:user_id"`
	Phone        string     `gorm:"column:phone"`
	Scene        string     `gorm:"column:scene"`
	Content      string     `gorm:"column:content"`
	Status       string     `gorm:"column:status"`
	SentAt       *time.Time `gorm:"column:sent_at"`
	CreatedAt    time.Time  `gorm:"column:created_at"`
	ErrorMessage string     `gorm:"column:error_message"`
}
