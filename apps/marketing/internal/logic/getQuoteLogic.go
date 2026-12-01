package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetQuoteLogic {
	return &GetQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 玩法域跨服务只读 ──
func (l *GetQuoteLogic) GetQuote(in *marketing.GetQuoteReq) (*marketing.GetQuoteResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.GetQuoteResp{}, nil
}
