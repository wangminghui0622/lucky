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

type CreateCollectionSetLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateCollectionSetLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateCollectionSetLogic {
	return &CreateCollectionSetLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateCollectionSetLogic) CreateCollectionSet(in *gacha.CreateCollectionSetRequest) (*gacha.CollectionSet, error) {
	tenant, err := collectionTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	code := strings.TrimSpace(in.Code)
	name := strings.TrimSpace(in.Name)
	configJSON := in.ConfigJson
	if configJSON == "" {
		configJSON = "{}"
	}
	statusValue := in.Status
	if statusValue == 0 {
		statusValue = 1
	}
	if err := validateCollectionSet(code, name, in.AccumulateType, in.CycleType, statusValue, configJSON); err != nil {
		return nil, err
	}
	var count int64
	if err := l.svcCtx.DB.WithContext(l.ctx).Model(&collectionSetRow{}).
		Where("tenant_id = ? AND code = ?", tenant, code).Count(&count).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取图鉴集合失败")
	}
	if count > 0 {
		return nil, status.Error(codes.InvalidArgument, "集合编码已存在")
	}
	now := time.Now()
	row := &collectionSetRow{
		TenantID: tenant, Code: code, Name: name, Version: 1, Status: statusValue,
		AccumulateType: in.AccumulateType, CycleType: in.CycleType, Sort: in.Sort,
		ConfigJSON: configJSON, StartAt: in.StartAt, EndAt: in.EndAt,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Create(row).Error; err != nil {
		return nil, status.Error(codes.Internal, "创建图鉴集合失败")
	}
	return collectionView(row), nil
}
