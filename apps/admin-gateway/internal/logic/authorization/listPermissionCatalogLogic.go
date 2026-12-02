package authorization

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPermissionCatalogLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewListPermissionCatalogLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPermissionCatalogLogic {
	return &ListPermissionCatalogLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *ListPermissionCatalogLogic) ListPermissionCatalog() (*types.ListPermissionCatalogResp, error) {
	resp, err := l.svcCtx.OpsRpc.ListPermissionCatalog(l.ctx, &ops.ListPermissionCatalogRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.ListPermissionCatalogResp{Resources: make([]types.PermissionCatalogResource, 0, len(resp.Resources))}
	for _, resource := range resp.Resources {
		item := types.PermissionCatalogResource{Code: resource.Code, Name: resource.Name,
			Actions: make([]types.PermissionCatalogAction, 0, len(resource.Actions))}
		for _, action := range resource.Actions {
			item.Actions = append(item.Actions, types.PermissionCatalogAction{Code: action.Code, Name: action.Name})
		}
		out.Resources = append(out.Resources, item)
	}
	return out, nil
}
