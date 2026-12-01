package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListCouponTemplateVersionsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCouponTemplateVersionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCouponTemplateVersionsLogic {
	return &ListCouponTemplateVersionsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListCouponTemplateVersionsLogic) ListCouponTemplateVersions(in *marketing.ListCouponTemplateVersionsRequest) (*marketing.ListCouponTemplateVersionsReply, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListCouponTemplateVersionsReply{}, nil
}
