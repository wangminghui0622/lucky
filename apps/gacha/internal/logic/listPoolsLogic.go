package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPoolsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoolsLogic {
	return &ListPoolsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListPoolsLogic) ListPools(in *gacha.ListPoolsRequest) (*gacha.ListPoolsResponse, error) {
	limit := pageSize(in.PageSize)
	offset := parseOffset(in.PageToken)
	pools, err := l.svcCtx.Store.ListPools(l.ctx, -1, offset, limit, false)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListPoolsResponse{}
	for i := range pools {
		out.Pools = append(out.Pools, toPool(&pools[i]))
	}
	out.NextPageToken = nextToken(offset, limit, len(pools))
	return out, nil
}
