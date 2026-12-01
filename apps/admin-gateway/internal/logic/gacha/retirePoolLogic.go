package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/gacha/gacha"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"
)

type RetirePoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewRetirePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetirePoolLogic {
	return &RetirePoolLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *RetirePoolLogic) RetirePool(req *types.PoolKeyReq) (*types.PoolDetail, error) {
	resp, err := l.svcCtx.GachaRpc.RetirePool(l.ctx, &gacha.RetirePoolRequest{
		PoolId: req.PoolId, RequestId: uuid.NewString(),
	})
	if err != nil {
		return nil, err
	}
	return toPoolDetail(resp.Pool), nil
}
