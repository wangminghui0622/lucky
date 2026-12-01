package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetCouponTemplateByNoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetCouponTemplateByNoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetCouponTemplateByNoLogic {
	return &GetCouponTemplateByNoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// GetCouponTemplateByNo 按模板单号查券模板（玩法发奖展示券名；NotFound 调用方静默降级）
func (l *GetCouponTemplateByNoLogic) GetCouponTemplateByNo(in *marketing.GetCouponTemplateByNoReq) (*marketing.CouponTemplateItem, error) {
	// todo: add your logic here and delete this line

	return &marketing.CouponTemplateItem{}, nil
}
