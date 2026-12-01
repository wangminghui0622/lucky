// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PoolListLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 赏池列表
func NewPoolListLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PoolListLogic {
	return &PoolListLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PoolListLogic) PoolList() (resp *types.PoolListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
