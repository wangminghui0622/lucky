package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishCouponTemplateLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewPublishCouponTemplateLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishCouponTemplateLogic {
	return &PublishCouponTemplateLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 控制台：券模板不可变版本/发券/忠诚度默认值（消息形状 promotion）──
func (l *PublishCouponTemplateLogic) PublishCouponTemplate(in *marketing.PublishCouponTemplateRequest) (*marketing.CouponTemplate, error) {
	// todo: add your logic here and delete this line

	return &marketing.CouponTemplate{}, nil
}
