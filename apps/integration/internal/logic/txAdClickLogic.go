package logic

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TxAdClickLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewTxAdClickLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TxAdClickLogic {
	return &TxAdClickLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func truncateUTF8(raw string, max int) string {
	raw = strings.TrimSpace(raw)
	if len(raw) <= max {
		return raw
	}
	// Cut on a UTF-8 rune boundary when possible.
	cut := max
	for cut > 0 && raw[cut]&0xc0 == 0x80 {
		cut--
	}
	if cut == 0 {
		cut = max
	}
	return raw[:cut]
}

func (l *TxAdClickLogic) TxAdClick(in *integration.TxAdClickReq) (*integration.TxAdClickResp, error) {
	if in == nil || in.TenantId == 0 || strings.TrimSpace(in.WechatOpenId) == "" {
		return nil, status.Error(codes.InvalidArgument, "tenant_id and wechat_open_id required")
	}
	openID := truncateUTF8(in.WechatOpenId, 128)
	clickTime, _ := strconv.ParseInt(strings.TrimSpace(in.ClickTime), 10, 64)
	if clickTime < 0 {
		clickTime = 0
	}
	var count int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(`SELECT COUNT(*) FROM integration_tx_ad_click
		WHERE tenant_id = ? AND wechat_open_id = ?`, in.TenantId, openID).Scan(&count).Error; err != nil {
		return nil, status.Error(codes.Internal, "tx ad click: "+err.Error())
	}
	if count > 0 {
		return &integration.TxAdClickResp{}, nil
	}
	// INSERT IGNORE also covers concurrent requests racing on the unique key.
	if err := l.svcCtx.DB.WithContext(l.ctx).Exec(`INSERT IGNORE INTO integration_tx_ad_click
		(tenant_id, account_id, click_id, click_time, wechat_open_id, device_os_type, created_at)
		VALUES (?, ?, ?, ?, ?, ?, NOW(3))`,
		in.TenantId, truncateUTF8(in.AccountId, 64), truncateUTF8(in.ClickId, 128),
		clickTime, openID, truncateUTF8(in.DeviceOsType, 32)).Error; err != nil {
		return nil, status.Error(codes.Internal, "tx ad click: "+err.Error())
	}
	return &integration.TxAdClickResp{}, nil
}
