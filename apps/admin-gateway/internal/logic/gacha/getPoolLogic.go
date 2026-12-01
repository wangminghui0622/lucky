// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetPoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 赏池详情（gacha.pool:read）
func NewGetPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetPoolLogic {
	return &GetPoolLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *GetPoolLogic) GetPool(req *types.PoolKeyReq) (resp *types.PoolDetail, err error) {
	// todo: add your logic here and delete this line

	return
}
