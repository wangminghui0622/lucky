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

type CreateIPLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreateIPLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreateIPLogic {
	return &CreateIPLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *CreateIPLogic) CreateIP(in *catalog.CreateIPRequest) (*catalog.IP, error) {
	name := strings.TrimSpace(in.Name)
	if name == "" || len([]rune(name)) > 128 {
		return nil, status.Error(codes.InvalidArgument, "IP 名称不能为空且不能超过 128 字")
	}
	if in.SortWeight < 0 {
		return nil, status.Error(codes.InvalidArgument, "排序权重不能为负")
	}
	row, err := l.svcCtx.Store.CreateIP(l.ctx, currentTenant(l.ctx), name, in.SortWeight)
	if errors.Is(err, store.ErrDuplicate) {
		return nil, status.Error(codes.AlreadyExists, "IP 名称已存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &catalog.IP{IpId: row.ID, Name: row.Name, SortWeight: row.SortWeight}, nil
}
