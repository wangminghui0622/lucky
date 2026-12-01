package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpsertPopupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertPopupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertPopupLogic {
	return &UpsertPopupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *UpsertPopupLogic) UpsertPopup(in *marketing.UpsertPopupRequest) (*marketing.Popup, error) {
	// todo: add your logic here and delete this line

	return &marketing.Popup{}, nil
}
