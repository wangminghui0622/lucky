package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetUserFinanceLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetUserFinanceLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetUserFinanceLogic {
	return &GetUserFinanceLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 控制台用户财务/绑定信息 ──
func (l *GetUserFinanceLogic) GetUserFinance(in *identity.GetUserFinanceReq) (*identity.UserFinance, error) {
	// todo: add your logic here and delete this line

	return &identity.UserFinance{}, nil
}
