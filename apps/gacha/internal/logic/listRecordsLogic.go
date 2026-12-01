package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListRecordsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListRecordsLogic {
	return &ListRecordsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListRecordsLogic) ListRecords(in *gacha.ListRecordsRequest) (*gacha.ListRecordsResponse, error) {
	limit := pageSize(in.PageSize)
	offset := parseOffset(in.PageToken)
	orders, err := l.svcCtx.Store.ListRecords(l.ctx, in.UserId, in.PoolId, offset, limit)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListRecordsResponse{}
	for i := range orders {
		out.Records = append(out.Records, toOrder(&orders[i]))
	}
	out.NextPageToken = nextToken(offset, limit, len(orders))
	return out, nil
}
