package logic

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetCampaignBoxEntitlementLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCampaignBoxEntitlementLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCampaignBoxEntitlementLogic {
	return &GetCampaignBoxEntitlementLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetCampaignBoxEntitlementLogic) GetCampaignBoxEntitlement(in *marketing.GetCampaignBoxEntitlementReq) (*marketing.GetCampaignBoxEntitlementResp, error) {
	tenant, err := couponTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	entitlementNo := strings.TrimSpace(in.EntitlementNo)
	if in.UserId <= 0 || entitlementNo == "" {
		return nil, status.Error(codes.InvalidArgument, "user_id and entitlement_no required")
	}
	var row struct {
		EntitlementNo string `gorm:"column:entitlement_no"`
		BoxID         int64  `gorm:"column:box_id"`
		Status        int64  `gorm:"column:status"`
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Table("campaign_box_entitlements").
		Select("entitlement_no, box_id, status").
		Where("tenant_id = ? AND user_id = ? AND entitlement_no = ?", tenant, in.UserId, entitlementNo).
		Limit(1).Scan(&row)
	if res.Error != nil {
		return nil, status.Error(codes.Internal, res.Error.Error())
	}
	if row.EntitlementNo == "" {
		if id, parseErr := strconv.ParseInt(entitlementNo, 10, 64); parseErr == nil && id > 0 {
			res = l.svcCtx.DB.WithContext(l.ctx).Table("campaign_box_entitlements").
				Select("entitlement_no, box_id, status").
				Where("tenant_id = ? AND user_id = ? AND id = ?", tenant, in.UserId, id).
				Limit(1).Scan(&row)
			if res.Error != nil {
				return nil, status.Error(codes.Internal, res.Error.Error())
			}
		}
	}
	if row.EntitlementNo == "" {
		return nil, status.Error(codes.NotFound, "campaign box entitlement not found")
	}
	return &marketing.GetCampaignBoxEntitlementResp{
		EntitlementNo: row.EntitlementNo, BoxId: row.BoxID, Status: row.Status,
	}, nil
}
