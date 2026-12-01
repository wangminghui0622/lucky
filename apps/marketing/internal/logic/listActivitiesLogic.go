package logic

import (
	"context"

	"lucky/apps/marketing/internal/svc"
	"lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListActivitiesLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListActivitiesLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListActivitiesLogic {
	return &ListActivitiesLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListActivitiesLogic) ListActivities(in *marketing.ListActivitiesRequest) (*marketing.ListActivitiesReply, error) {
	tenant := int64(in.TenantId)
	if tenant <= 0 {
		tenant = currentTenant(l.ctx)
	}
	page, size := pageParams(in.Page, in.PageSize)
	rows, total, err := l.svcCtx.Content.ListActivities(l.ctx, uint64(tenant), in.Keyword, page, size)
	if err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	reply := &marketing.ListActivitiesReply{Total: uint64(total)}
	for i := range rows {
		reply.Items = append(reply.Items, activityToProto(&rows[i]))
	}
	return reply, nil
}
