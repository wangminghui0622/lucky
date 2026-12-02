package logic

import (
	"context"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListPermissionCatalogLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListPermissionCatalogLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListPermissionCatalogLogic {
	return &ListPermissionCatalogLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func actions(codes ...string) []*ops.PermissionCatalogAction {
	out := make([]*ops.PermissionCatalogAction, 0, len(codes))
	for _, code := range codes {
		out = append(out, &ops.PermissionCatalogAction{Code: code, Name: code})
	}
	return out
}

func (l *ListPermissionCatalogLogic) ListPermissionCatalog(in *ops.ListPermissionCatalogRequest) (*ops.ListPermissionCatalogReply, error) {
	resources := []struct {
		code    string
		name    string
		actions []string
	}{
		{"gacha.pool", "赏池管理", []string{"read", "create", "write", "publish", "delete"}},
		{"gacha.match", "对对碰管理", []string{"read", "create", "write", "publish"}},
		{"catalog.product", "商品管理", []string{"read", "create", "write", "publish", "delete"}},
		{"catalog.directory", "IP/品牌/系列", []string{"read", "create", "write"}},
		{"campaign", "活动管理", []string{"read", "create", "write", "publish"}},
		{"promotion.coupon_template", "优惠券模板", []string{"read", "create", "write", "publish", "grant"}},
		{"promotion.coupon_pool", "优惠券池", []string{"read", "create", "write"}},
		{"promotion.user_coupon", "用户优惠券", []string{"read", "grant"}},
		{"promotion.tenant_loyalty", "忠诚度配置", []string{"read", "write"}},
		{"task.plan", "任务计划", []string{"read", "create", "write", "request_publication", "approve_publication", "publish"}},
		{"task.progress", "任务进度", []string{"read"}},
		{"users", "客户管理", []string{"read", "create", "write"}},
		{"reports", "报表", []string{"read"}},
		{"authorization.role", "角色权限", []string{"read", "create", "write"}},
		{"risk.case", "风控", []string{"read", "write"}},
		{"eligibility.policy", "条件政策", []string{"read", "create", "write", "publish"}},
		{"system.content", "系统内容", []string{"read", "create", "write", "publish"}},
	}
	out := &ops.ListPermissionCatalogReply{Resources: make([]*ops.PermissionCatalogResource, 0, len(resources))}
	for _, res := range resources {
		out.Resources = append(out.Resources, &ops.PermissionCatalogResource{
			Code: res.code, Name: res.name, Actions: actions(res.actions...),
		})
	}
	return out, nil
}
