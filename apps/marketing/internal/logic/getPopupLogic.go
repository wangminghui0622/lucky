package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPopupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetPopupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPopupLogic {
	return &GetPopupLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *GetPopupLogic) GetPopup(in *marketing.GetPopupRequest) (*marketing.Popup, error) {
	// todo: add your logic here and delete this line

	return &marketing.Popup{}, nil
}
