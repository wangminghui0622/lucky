package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type CommitQuoteLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCommitQuoteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CommitQuoteLogic {
	return &CommitQuoteLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// CommitQuote：quote LOCKED→USED（幂等）
func (l *CommitQuoteLogic) CommitQuote(in *marketing.CommitQuoteReq) (*marketing.CommitQuoteResp, error) {
	// todo: add your logic here and delete this line

	return &marketing.CommitQuoteResp{}, nil
}
