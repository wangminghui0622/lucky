package gacha

import (
	"context"

	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type InfiniteRecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInfiniteRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InfiniteRecordsLogic {
	return &InfiniteRecordsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InfiniteRecordsLogic) InfiniteRecords(req *types.InfiniteRecordsReq) (*types.InfiniteRecordListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	page := req.Page
	if page <= 0 {
		page = 1
	}
	size := req.PageSize
	if size <= 0 {
		size = 10
	}
	if size > 100 {
		size = 100
	}
	resp, err := l.svcCtx.GachaRpc.Infinite().ListRecords(l.ctx, &infinitepb.ListRecordsRequest{
		UserId: userID, PoolId: req.PoolId, PageSize: int32(size), PageToken: pageToken(page, size),
	})
	if err != nil {
		return nil, err
	}
	out := &types.InfiniteRecordListResp{NextPageToken: resp.NextPageToken}
	for _, order := range resp.Records {
		out.List = append(out.List, toInfiniteRecord(order))
	}
	return out, nil
}
