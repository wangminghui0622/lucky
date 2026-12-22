package logic

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"gorm.io/gorm"
)

func loadUserShipmentOrder(ctx context.Context, svcCtx *svc.ServiceContext, tenant, userID uint64, orderNo string) (*ops.ShipmentOrder, error) {
	orderNo = strings.TrimSpace(orderNo)
	if tenant == 0 || userID == 0 || orderNo == "" {
		return nil, gorm.ErrRecordNotFound
	}
	var row shipmentOrderRow
	if err := svcCtx.DB.WithContext(ctx).Raw(`SELECT id, order_no, user_id, reservation_id, status, created_at, paid_at,
		submitted_days, shipped_at, completed_at, closed_at, closed_by, close_reason, assets_released,
		remark, receiver_name, receiver_phone, receiver_address, logistics_company, tracking_no
		FROM admin_shipment_orders
		WHERE tenant_id=? AND user_id=? AND order_no=? ORDER BY id DESC LIMIT 1`,
		tenant, userID, orderNo).Scan(&row).Error; err != nil {
		return nil, err
	}
	if row.ID == 0 {
		return nil, gorm.ErrRecordNotFound
	}
	items, err := loadShipmentItems(ctx, svcCtx, tenant, row.ID)
	if err != nil {
		return nil, err
	}
	return shipmentToProto(&row, items), nil
}

func generateUserShipmentOrderNo() (string, error) {
	const digits = 18
	var builder strings.Builder
	builder.WriteString("FH")
	max := big.NewInt(10)
	for i := 0; i < digits; i++ {
		n, err := rand.Int(rand.Reader, max)
		if err != nil {
			return "", err
		}
		builder.WriteByte(byte('0' + n.Int64()))
	}
	return builder.String(), nil
}

func shipmentNotFound(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return gorm.ErrRecordNotFound
	}
	return err
}
