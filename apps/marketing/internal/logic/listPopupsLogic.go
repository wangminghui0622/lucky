package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPopupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPopupsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPopupsLogic {
	return &ListPopupsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 弹窗列表 ──
func (l *ListPopupsLogic) ListPopups(in *marketing.ListPopupsRequest) (*marketing.ListPopupsReply, error) {
	// todo: add your logic here and delete this line

	return &marketing.ListPopupsReply{}, nil
}
