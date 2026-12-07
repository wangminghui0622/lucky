package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCampaignBoxEntitlementsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCampaignBoxEntitlementsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCampaignBoxEntitlementsLogic {
	return &ListCampaignBoxEntitlementsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListCampaignBoxEntitlementsLogic) ListCampaignBoxEntitlements(in *marketing.ListCampaignBoxEntitlementsReq) (*marketing.ListCampaignBoxEntitlementsResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	var rows []struct {
		EntitlementNo string `gorm:"column:entitlement_no"`
		BoxID         int64  `gorm:"column:box_id"`
		BoxName       string `gorm:"column:box_name"`
		Status        int64  `gorm:"column:status"`
		GrantedAt     int64  `gorm:"column:granted_at"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("campaign_box_entitlements AS e").
		Select(`e.entitlement_no, e.box_id, COALESCE(p.name, '') AS box_name,
			e.status, UNIX_TIMESTAMP(e.granted_at) AS granted_at`).
		Joins("LEFT JOIN gacha_play.infinite_pools p ON p.id = e.box_id").
		Where("e.tenant_id = ? AND e.user_id = ?", tenant, in.UserId).
		Order("e.id DESC").
		Limit(100).
		Scan(&rows).Error; err != nil {
		return nil, err
	}
	out := &marketing.ListCampaignBoxEntitlementsResp{Items: make([]*marketing.EntitlementItem, 0, len(rows))}
	for _, row := range rows {
		out.Items = append(out.Items, &marketing.EntitlementItem{
			EntitlementNo: row.EntitlementNo, BoxId: row.BoxID, BoxName: row.BoxName,
			Status: row.Status, GrantedAt: row.GrantedAt,
		})
	}
	return out, nil
}
