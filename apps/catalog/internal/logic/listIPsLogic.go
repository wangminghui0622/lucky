package logic

import (
	"context"
	"strings"

	"lucky/apps/catalog/catalog"
	"lucky/apps/catalog/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListIPsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListIPsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListIPsLogic {
	return &ListIPsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListIPsLogic) ListIPs(in *catalog.ListIPsRequest) (*catalog.ListIPsReply, error) {
	page := in.Page
	if page == 0 {
		page = 1
	}
	pageSize := in.PageSize
	if pageSize == 0 {
		pageSize = 15
	}
	if pageSize > 100 {
		pageSize = 100
	}
	rows, total, err := l.svcCtx.Store.ListIPs(l.ctx, currentTenant(l.ctx), strings.TrimSpace(in.Keyword), page, pageSize)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &catalog.ListIPsReply{Total: uint64(total), Page: page, PageSize: pageSize}
	for _, row := range rows {
		reply.Ips = append(reply.Ips, &catalog.IP{IpId: row.ID, Name: row.Name, SortWeight: row.SortWeight})
	}
	return reply, nil
}

func currentTenant(ctx context.Context) uint64 {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 1
	}
	return uint64(id)
}
