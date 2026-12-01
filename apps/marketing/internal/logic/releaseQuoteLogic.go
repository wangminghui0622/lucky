package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReleaseQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReleaseQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReleaseQuoteLogic {
	return &ReleaseQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ReleaseQuote：quote LOCKED→RELEASED、券/资格 LOCKED→AVAILABLE（USED 不回退）
func (l *ReleaseQuoteLogic) ReleaseQuote(in *marketing.ReleaseQuoteReq) (*marketing.ReleaseQuoteResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.ReleaseQuoteResp{}, nil
}
