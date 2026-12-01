package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type VoidPoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewVoidPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VoidPoolLogic {
	return &VoidPoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *VoidPoolLogic) VoidPool(req *types.VoidPoolReq) (*types.PoolDetail, error) {
	resp, err := l.svcCtx.GachaRpc.VoidPool(l.ctx, &gacha.VoidPoolRequest{
		PoolId: req.PoolId, RequestId: uuid.NewString(), Reason: req.Reason,
	})
	if err != nil {
		return nil, err
	}
	return toPoolDetail(resp.Pool), nil
}
