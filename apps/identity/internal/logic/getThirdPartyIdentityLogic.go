package logic

import (
	"context"

	"lucky/apps/identity/identity"
	"lucky/apps/identity/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type GetThirdPartyIdentityLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewGetThirdPartyIdentityLogic(ctx context.Context, svcCtx *svc.ServiceContext) *GetThirdPartyIdentityLogic {
	return &GetThirdPartyIdentityLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *GetThirdPartyIdentityLogic) GetThirdPartyIdentity(in *identity.GetThirdPartyIdentityReq) (*identity.GetThirdPartyIdentityResp, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request required")
	}
	kind, err := thirdPartyKindFromProto(in.Kind)
	if err != nil {
		return nil, err
	}
	openID, unionID, err := thirdPartyGet(l.ctx, l.svcCtx, uint64(in.TenantId), uint64(in.UserId), kind)
	if err != nil {
		return nil, err
	}
	return &identity.GetThirdPartyIdentityResp{OpenId: openID, UnionId: unionID}, nil
}
