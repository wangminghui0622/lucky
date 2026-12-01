package gacha

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type BoxRecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBoxRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BoxRecordsLogic {
	return &BoxRecordsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BoxRecordsLogic) BoxRecords(req *types.PageReq) (*types.BoxOpenRecordsResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.GachaRpc.ListBoxOpenRecords(l.ctx, &gacha.ListBoxOpenRecordsRequest{
		UserId:    userID,
		PageSize:  int32(req.PageSize),
		PageToken: pageToken(req.Page, req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.BoxOpenRecordsResp{NextPageToken: resp.NextPageToken}
	for _, record := range resp.Records {
		out.List = append(out.List, toBoxOpenRecord(record))
	}
	return out, nil
}
