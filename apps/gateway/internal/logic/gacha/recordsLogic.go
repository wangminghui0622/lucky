// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package gacha

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type RecordsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 参与记录
func NewRecordsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecordsLogic {
	return &RecordsLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *RecordsLogic) Records(req *types.RecordsReq) (resp *types.RecordListResp, err error) {
	// todo: add your logic here and delete this line

	return
}
