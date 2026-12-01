// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type UpdatePoolLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 编辑赏池（gacha.pool:write；仅 DRAFT）
func NewUpdatePoolLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UpdatePoolLogic {
	return &UpdatePoolLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *UpdatePoolLogic) UpdatePool(req *types.UpdatePoolReq) (resp *types.PoolDetail, err error) {
	// todo: add your logic here and delete this line

	return
}
