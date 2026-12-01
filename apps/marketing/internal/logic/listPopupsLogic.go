package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListPopupsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPopupsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPopupsLogic {
	return &ListPopupsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListPopupsLogic) ListPopups(in *marketing.ListPopupsRequest) (*marketing.ListPopupsReply, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	page, size := pageParams(in.Page, in.PageSize)
	rows, total, err := l.svcCtx.Content.ListPopups(l.ctx, uint64(tenant), page, size)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &marketing.ListPopupsReply{Total: uint64(total)}
	for i := range rows {
		reply.Items = append(reply.Items, popupToProto(&rows[i]))
	}
	return reply, nil
}
