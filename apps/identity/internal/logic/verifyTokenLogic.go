package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type VerifyTokenLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVerifyTokenLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VerifyTokenLogic {
	return &VerifyTokenLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *VerifyTokenLogic) VerifyToken(in *identity.VerifyTokenReq) (*identity.VerifyTokenResp, error) {
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	c, err := parseToken(l.svcCtx.Config.JwtSecret, in.Token)
	if err != nil || c.TenantId != tenant || c.UserId <= 0 {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	user, err := l.svcCtx.Store.GetByID(l.ctx, c.UserId)
	if err != nil {
		return nil, status.Error(codes.Unauthenticated, "invalid token")
	}
	return &identity.VerifyTokenResp{
		UserId: user.ID, Username: user.Username, Nickname: user.Nickname, PublicUserId: user.PublicID.String,
	}, nil
}
