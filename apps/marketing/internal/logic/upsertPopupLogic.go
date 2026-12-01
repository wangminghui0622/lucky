package logic

import (
	"context"
	"errors"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpsertPopupLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpsertPopupLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpsertPopupLogic {
	return &UpsertPopupLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpsertPopupLogic) UpsertPopup(in *marketing.UpsertPopupRequest) (*marketing.Popup, error) {
	if in.Popup == nil {
		return nil, status.Error(codes.InvalidArgument, "弹窗内容必填")
	}
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	item := in.Popup
	row := &store.PopupRow{
		ID: item.Id, ActiveDisplay: boolInt(item.ActiveDisplay), Status: item.Status, SortOrder: item.SortOrder,
		Name: item.Name, Type: item.Type, Condition: item.Condition, JumpType: item.JumpType,
		JumpTarget: item.JumpTarget, ImageURL: item.ImageUrl, Content: item.Content, TenantID: tenant,
	}
	saved, err := l.svcCtx.Content.UpsertPopup(l.ctx, row)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "弹窗不存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return popupToProto(saved), nil
}
