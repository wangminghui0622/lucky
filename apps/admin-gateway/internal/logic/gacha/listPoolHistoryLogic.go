package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	gachapb "lucky/apps/gacha/gacha"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPoolHistoryLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPoolHistoryLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPoolHistoryLogic {
	return &ListPoolHistoryLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListPoolHistoryLogic) ListPoolHistory(poolID int64) (*types.ListPoolHistoryResp, error) {
	reply, err := l.svcCtx.GachaRpc.ListPoolHistory(l.ctx, &gachapb.ListPoolHistoryRequest{PoolId: poolID})
	if err != nil {
		return nil, err
	}
	out := &types.ListPoolHistoryResp{Items: make([]types.PoolHistoryItem, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, types.PoolHistoryItem{
			Id: item.Id, Mode: item.Mode, Action: item.Action,
			BeforeJson: item.BeforeJson, AfterJson: item.AfterJson,
			Reason: item.Reason, OperatorId: item.OperatorId, CreatedAt: item.CreatedAt,
		})
	}
	return out, nil
}
