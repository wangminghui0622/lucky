package logic

import (
	"context"
	"strings"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListCollectionSetsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListCollectionSetsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListCollectionSetsLogic {
	return &ListCollectionSetsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListCollectionSetsLogic) ListCollectionSets(in *gacha.ListCollectionSetsRequest) (*gacha.ListCollectionSetsResponse, error) {
	tenant, err := collectionTenant(l.ctx)
	if err != nil {
		return nil, err
	}
	page, pageSize := in.Page, in.PageSize
	if page <= 0 {
		page = 1
	}
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 200 {
		pageSize = 200
	}
	query := l.svcCtx.DB.WithContext(l.ctx).Model(&collectionSetRow{}).Where("tenant_id = ?", tenant)
	if keyword := strings.TrimSpace(in.Keyword); keyword != "" {
		like := "%" + keyword + "%"
		query = query.Where("code LIKE ? OR name LIKE ?", like, like)
	}
	if in.Status > 0 {
		query = query.Where("status = ?", in.Status)
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取图鉴集合失败")
	}
	var rows []collectionSetRow
	if err := query.Order("sort DESC, id DESC").Offset(int((page - 1) * pageSize)).Limit(int(pageSize)).Find(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, "读取图鉴集合失败")
	}
	out := &gacha.ListCollectionSetsResponse{
		Total: total, Page: page, PageSize: pageSize,
		Items: make([]*gacha.CollectionSet, 0, len(rows)),
	}
	for i := range rows {
		out.Items = append(out.Items, collectionView(&rows[i]))
	}
	return out, nil
}
