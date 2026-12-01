package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetOrderReportLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetOrderReportLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetOrderReportLogic {
	return &GetOrderReportLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 订单报表（按日期+用户聚合抽赏订单成本价）
func (l *GetOrderReportLogic) GetOrderReport(in *ops.OrderReportRequest) (*ops.OrderReportReply, error) {
	// todo: add your logic here and delete this line

	return &ops.OrderReportReply{}, nil
}
