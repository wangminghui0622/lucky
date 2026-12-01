package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponTemplatesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponTemplatesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponTemplatesLogic {
	return &ListCouponTemplatesLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListCouponTemplates 券模板列表（领取页；claimed=该用户是否已领过）
func (l *ListCouponTemplatesLogic) ListCouponTemplates(in *marketing.ListCouponTemplatesReq) (*marketing.ListCouponTemplatesResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListCouponTemplatesResp{}, nil
}
