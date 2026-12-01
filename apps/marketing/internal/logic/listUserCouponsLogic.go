package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListUserCouponsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListUserCouponsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListUserCouponsLogic {
	return &ListUserCouponsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListUserCoupons 我的券列表（含模板信息）
func (l *ListUserCouponsLogic) ListUserCoupons(in *marketing.ListUserCouponsReq) (*marketing.ListUserCouponsResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListUserCouponsResp{}, nil
}
