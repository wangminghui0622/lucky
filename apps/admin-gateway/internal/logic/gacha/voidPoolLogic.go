// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type VoidPoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 作废赏池（gacha.pool:void）
func NewVoidPoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VoidPoolLogic {
	return &VoidPoolLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *VoidPoolLogic) VoidPool(req *types.VoidPoolReq) (resp *types.PoolDetail, err error) {
	// todo: add your logic here and delete this line

	return
}
