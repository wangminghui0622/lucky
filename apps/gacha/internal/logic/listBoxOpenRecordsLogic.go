package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListBoxOpenRecordsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListBoxOpenRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBoxOpenRecordsLogic {
	return &ListBoxOpenRecordsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ListBoxOpenRecordsLogic) ListBoxOpenRecords(in *gacha.ListBoxOpenRecordsRequest) (*gacha.ListBoxOpenRecordsResponse, error) {
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	limit := pageSize(in.PageSize)
	offset := parseOffset(in.PageToken)
	records, err := l.svcCtx.Store.ListBoxOpenRecords(l.ctx, in.UserId, offset, limit)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListBoxOpenRecordsResponse{}
	for i := range records {
		out.Records = append(out.Records, toBoxOpenRecord(&records[i]))
	}
	out.NextPageToken = nextToken(offset, limit, len(records))
	return out, nil
}
