// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RetirePoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 停售赏池（gacha.pool:publish）
func NewRetirePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RetirePoolLogic {
	return &RetirePoolLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RetirePoolLogic) RetirePool(req *types.PoolKeyReq) (resp *types.PoolDetail, err error) {
	// todo: add your logic here and delete this line

	return
}
