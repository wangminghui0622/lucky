package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ResolveUserByThirdPartyLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResolveUserByThirdPartyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveUserByThirdPartyLogic {
	return &ResolveUserByThirdPartyLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *ResolveUserByThirdPartyLogic) ResolveUserByThirdParty(in *identity.ResolveUserByThirdPartyReq) (*identity.ResolveUserByThirdPartyResp, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	kind, err := thirdPartyKindFromProto(in.Kind)
	if err != nil {
		return nil, err
	}
	userID, err := thirdPartyResolve(l.ctx, l.svcCtx, uint64(in.TenantId), kind, in.OpenId)
	if err != nil {
		return nil, err
	}
	return &identity.ResolveUserByThirdPartyResp{UserId: userID}, nil
}
