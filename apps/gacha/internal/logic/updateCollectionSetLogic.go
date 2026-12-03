package logic

import (
	"context"
	"strings"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type UpdateCollectionSetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateCollectionSetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateCollectionSetLogic {
	return &UpdateCollectionSetLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateCollectionSetLogic) UpdateCollectionSet(in *gacha.UpdateCollectionSetRequest) (*gacha.CollectionSet, error) {
	tenant, err := collectionTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	row, err := findCollectionSet(l.ctx, l.svcCtx.DB, tenant, in.Id)
	if err != nil {
		return nil, err
	}
	name := strings.TrimSpace(in.Name)
	configJSON := in.ConfigJson
	if configJSON == "" {
		configJSON = "{}"
	}
	if err := validateCollectionSet(row.Code, name, in.AccumulateType, in.CycleType, in.Status, configJSON); err != nil {
		return nil, err
	}
	version := row.Version
	if configJSON != row.ConfigJSON {
		version++
	}
	now := time.Now()
	if err := l.svcCtx.DB.WithContext(l.ctx).Model(&collectionSetRow{}).
		Where("tenant_id = ? AND id = ?", tenant, row.ID).
		Updates(map[string]any{
			"name": name, "accumulate_type": in.AccumulateType, "cycle_type": in.CycleType,
			"sort": in.Sort, "status": in.Status, "config_json": configJSON,
			"start_at": in.StartAt, "end_at": in.EndAt, "version": version, "updated_at": now,
		}).Error; err != nil {
		return nil, status.Error(codes.Internal, "更新图鉴集合失败")
	}
	row.Name = name
	row.AccumulateType = in.AccumulateType
	row.CycleType = in.CycleType
	row.Sort = in.Sort
	row.Status = in.Status
	row.ConfigJSON = configJSON
	row.StartAt = in.StartAt
	row.EndAt = in.EndAt
	row.Version = version
	row.UpdatedAt = now
	return collectionView(row), nil
}
