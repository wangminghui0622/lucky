package logic

import (
	"context"
	"errors"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/store"
	"lucky/apps/catalog/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type CreateBrandLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateBrandLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateBrandLogic {
	return &CreateBrandLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateBrandLogic) CreateBrand(in *catalog.CreateBrandRequest) (*catalog.Brand, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 128 {
		return nil, status.Error(codes.InvalidArgument, "品牌名称不能为空且不能超过 128 字")
	}
	logo := strings.TrimSpace(in.Logo)
	if len(logo) > 512 {
		return nil, status.Error(codes.InvalidArgument, "Logo 地址过长")
	}
	row, err := l.svcCtx.Store.CreateBrand(l.ctx, currentTenant(l.ctx), name, logo)
	if errors.Is(err, store.ErrDuplicate) {
		return nil, status.Error(codes.AlreadyExists, "品牌名称已存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &catalog.Brand{BrandId: row.ID, Name: row.Name, Logo: row.Logo}, nil
}
