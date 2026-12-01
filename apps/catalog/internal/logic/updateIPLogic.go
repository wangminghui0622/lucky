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

type UpdateIPLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUpdateIPLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdateIPLogic {
	return &UpdateIPLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *UpdateIPLogic) UpdateIP(in *catalog.UpdateIPRequest) (*catalog.IP, error) {
	name := strings.TrimSpace(in.Name)
	if in.IpId == 0 || name == "" || len([]rune(name)) > 128 {
		return nil, status.Error(codes.InvalidArgument, "IP ID 或名称无效")
	}
	if in.SortWeight < 0 {
		return nil, status.Error(codes.InvalidArgument, "排序权重不能为负")
	}
	row, err := l.svcCtx.Store.UpdateIP(l.ctx, currentTenant(l.ctx), in.IpId, name, in.SortWeight)
	if errors.Is(err, store.ErrNotFound) {
		return nil, status.Error(codes.NotFound, "IP 不存在")
	}
	if errors.Is(err, store.ErrDuplicate) {
		return nil, status.Error(codes.AlreadyExists, "IP 名称已存在")
	}
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	return &catalog.IP{IpId: row.ID, Name: row.Name, SortWeight: row.SortWeight}, nil
}
