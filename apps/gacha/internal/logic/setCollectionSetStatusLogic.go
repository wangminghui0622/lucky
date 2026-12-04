package logic

import (
	"context"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type SetCollectionSetStatusLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewSetCollectionSetStatusLogic(ctx context.Context, svcCtx *svc.ServiceContext) *SetCollectionSetStatusLogic {
	return &SetCollectionSetStatusLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *SetCollectionSetStatusLogic) SetCollectionSetStatus(in *gacha.SetCollectionSetStatusRequest) (*gacha.CollectionSet, error) {
	tenant, err := collectionTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	if in.Status != collectionSetActive && in.Status != collectionSetFinished && in.Status != collectionSetOffline {
		return nil, status.Error(codes.InvalidArgument, "状态只能是 1/2/3")
	}
	row, err := findCollectionSet(l.ctx, l.svcCtx.DB, tenant, in.Id)
	if err != nil {
		return nil, err
	}
	now := time.Now()
	if err := l.svcCtx.DB.WithContext(l.ctx).Model(&collectionSetRow{}).
		Where("tenant_id = ? AND id = ?", tenant, row.ID).
		Updates(map[string]any{"status": in.Status, "updated_at": now}).Error; err != nil {
		return nil, status.Error(codes.Internal, "更新图鉴集合状态失败")
	}
	row.Status = in.Status
	row.UpdatedAt = now
	return collectionView(row), nil
}
