package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 参与记录
func NewRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecordsLogic {
	return &RecordsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RecordsLogic) Records(req *types.RecordsReq) (*types.RecordListResp, error) {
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
	resp, err := l.svcCtx.GachaRpc.ListRecords(l.ctx, &gacha.ListRecordsRequest{
		PoolId:    req.PoolId,
		UserId:    userID,
		PageSize:  int32(size),
		PageToken: pageToken(page, size),
	})
	if err != nil {
		return nil, err
	}
	out := &types.RecordListResp{}
	for _, order := range resp.Records {
		out.List = append(out.List, toRecord(order))
	}
	out.Total = int64(len(out.List))
	return out, nil
}
