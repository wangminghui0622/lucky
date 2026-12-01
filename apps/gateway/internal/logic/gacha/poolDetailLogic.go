// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PoolDetailLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 赏池详情（含奖品公示）
func NewPoolDetailLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PoolDetailLogic {
	return &PoolDetailLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PoolDetailLogic) PoolDetail(req *types.PoolDetailReq) (resp *types.PoolDetailResp, err error) {
	// todo: add your logic here and delete this line

	return
}
