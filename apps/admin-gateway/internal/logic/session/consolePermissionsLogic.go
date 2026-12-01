package session

import (
	"context"
	"errors"

	"lucky/apps/admin-gateway/internal/consoleauth"
	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ConsolePermissionsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewConsolePermissionsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ConsolePermissionsLogic {
	return &ConsolePermissionsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ConsolePermissionsLogic) ConsolePermissions() (*types.ListEffectiveGrantsResp, error) {
	claims := consoleauth.ClaimsFrom(l.ctx)
	if claims == nil {
		return nil, errors.New("缺少会话")
	}
	reply, err := l.svcCtx.OpsRpc.ListEffectiveGrants(l.ctx, &ops.ListEffectiveGrantsRequest{
		ActorId: claims.ActorID, TenantId: claims.TenantID, RoleIds: claims.Roles,
	})
	if err != nil {
		return nil, err
	}
	return toGrants(reply), nil
}
