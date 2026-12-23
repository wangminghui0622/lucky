package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type LinkThirdPartyIdentityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewLinkThirdPartyIdentityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *LinkThirdPartyIdentityLogic {
	return &LinkThirdPartyIdentityLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *LinkThirdPartyIdentityLogic) LinkThirdPartyIdentity(in *identity.LinkThirdPartyIdentityReq) (*identity.LinkThirdPartyIdentityResp, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	kind, err := thirdPartyKindFromProto(in.Kind)
	if err != nil {
		return nil, err
	}
	if err := thirdPartyLink(l.ctx, l.svcCtx, uint64(in.TenantId), uint64(in.UserId), kind, in.OpenId, in.UnionId); err != nil {
		return nil, err
	}
	return &identity.LinkThirdPartyIdentityResp{}, nil
}
