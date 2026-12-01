package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCreatePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePoolLogic {
	return &CreatePoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *CreatePoolLogic) CreatePool(req *types.CreatePoolReq) (*types.PoolDetail, error) {
	requestID := req.RequestId
	if requestID == "" {
		requestID = uuid.NewString()
	}
	resp, err := l.svcCtx.GachaRpc.CreatePool(l.ctx, &gacha.CreatePoolRequest{
		RequestId: requestID, Name: req.Name, TotalTickets: req.TotalTickets, PriceFen: req.PriceFen,
		BucketCount: req.BucketCount, ConfigJson: req.ConfigJson, Prizes: toPoolPrizes(req.Prizes),
	})
	if err != nil {
		return nil, err
	}
	return toPoolDetail(resp.Pool), nil
}
