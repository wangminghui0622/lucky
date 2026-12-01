package gacha

import (
	"context"
	"strings"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type OpenBoxLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewOpenBoxLogic(ctx context.Context, svcCtx *svc.ServiceContext) *OpenBoxLogic {
	return &OpenBoxLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *OpenBoxLogic) OpenBox(req *types.OpenBoxReq) (*types.OpenBoxResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(req.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.GachaRpc.OpenBox(l.ctx, &gacha.OpenBoxRequest{
		UserId:    userID,
		ItemId:    req.ItemId,
		RequestId: requestID,
	})
	if err != nil {
		return nil, err
	}
	return &types.OpenBoxResp{
		Box:  toWarehouseItem(resp.Box),
		Item: toWarehouseItem(resp.Item),
	}, nil
}
