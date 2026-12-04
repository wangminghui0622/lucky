package infinite

import (
	"context"
	"strconv"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/pkg/utils/pagination"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPoolsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoolsLogic {
	return &ListPoolsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListPoolsLogic) ListPools(req *types.PageReq) (*types.InfinitePoolListResp, error) {
	page, size := pagination.NormalizeInt(req.Page, req.PageSize, 20)
	token := ""
	if page > 1 {
		token = strconv.Itoa((page - 1) * size)
	}
	resp, err := l.svcCtx.GachaRpc.Infinite().ListAdminPools(l.ctx, &infinitepb.ListAdminPoolsRequest{
		PageSize: int32(size), PageToken: token,
	})
	if err != nil {
		return nil, err
	}
	out := &types.InfinitePoolListResp{NextPageToken: resp.NextPageToken}
	for _, pool := range resp.Pools {
		out.List = append(out.List, toPool(pool))
	}
	return out, nil
}
