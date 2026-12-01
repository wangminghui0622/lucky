package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsertActivityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertActivityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertActivityLogic {
	return &UpsertActivityLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpsertActivityLogic) UpsertActivity(in *marketing.UpsertActivityRequest) (*marketing.Activity, error) {
	// todo: add your logic here and delete this line

	return &marketing.Activity{}, nil
}
