package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListAdminPoolsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListAdminPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListAdminPoolsLogic {
	return &ListAdminPoolsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListAdminPoolsLogic) ListAdminPools(in *gacha.ListAdminPoolsRequest) (*gacha.ListAdminPoolsResponse, error) {
	status := int32(-2)
	if in.Status != gacha.PoolStatus_POOL_STATUS_UNSPECIFIED {
		status = int32(in.Status) - 1
	}
	limit := pageSize(in.PageSize)
	offset := parseOffset(in.PageToken)
	pools, err := l.svcCtx.Store.ListPools(l.ctx, status, offset, limit, true)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	out := &gacha.ListAdminPoolsResponse{}
	for i := range pools {
		out.Pools = append(out.Pools, toPool(&pools[i]))
	}
	out.NextPageToken = nextToken(offset, limit, len(pools))
	return out, nil
}
