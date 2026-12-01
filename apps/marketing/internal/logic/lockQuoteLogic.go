package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type LockQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLockQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LockQuoteLogic {
	return &LockQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// LockQuote：quote OPEN→LOCKED、券/资格 AVAILABLE→LOCKED（幂等）
func (l *LockQuoteLogic) LockQuote(in *marketing.LockQuoteReq) (*marketing.LockQuoteResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.LockQuoteResp{}, nil
}
