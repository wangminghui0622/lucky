package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type GetInviteInfoLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetInviteInfoLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetInviteInfoLogic {
	return &GetInviteInfoLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 邀请关系 ──
func (l *GetInviteInfoLogic) GetInviteInfo(in *identity.GetInviteInfoReq) (*identity.GetInviteInfoResp, error) {
	// todo: add your logic here and delete this line

	return &identity.GetInviteInfoResp{}, nil
}
