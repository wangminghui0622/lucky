package logic

import (
	"context"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
)

type RecycleUserBagItemsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewRecycleUserBagItemsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *RecycleUserBagItemsLogic {
	return &RecycleUserBagItemsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *RecycleUserBagItemsLogic) RecycleUserBagItems(in *ops.RecycleUserBagItemsRequest) (*ops.RecycleUserBagItemsReply, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	if len(in.Ids) == 0 {
		return &ops.RecycleUserBagItemsReply{}, nil
	}
	placeholders := make([]string, 0, len(in.Ids))
	args := []any{UserBagItemStatusRecycled, tenant, UserBagItemStatusInStock}
	for _, id := range in.Ids {
		placeholders = append(placeholders, "?")
		args = append(args, id)
	}
	res := l.svcCtx.DB.WithContext(l.ctx).Exec(`UPDATE admin_user_bag_items SET status=?
		WHERE tenant_id=? AND status=? AND id IN (`+strings.Join(placeholders, ",")+`)`, args...)
	if res.Error != nil {
		return nil, res.Error
	}
	return &ops.RecycleUserBagItemsReply{Recycled: uint32(res.RowsAffected)}, nil
}
