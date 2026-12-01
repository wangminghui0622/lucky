package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type TxAdClickLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewTxAdClickLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TxAdClickLogic {
	return &TxAdClickLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *TxAdClickLogic) TxAdClick(in *integration.TxAdClickReq) (*integration.TxAdClickResp, error) {
	// todo: add your logic here and delete this line

	return &integration.TxAdClickResp{}, nil
}
