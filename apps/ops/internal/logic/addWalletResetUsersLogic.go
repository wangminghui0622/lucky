package logic

import (
	"context"
	"strconv"
	"strings"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type AddWalletResetUsersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewAddWalletResetUsersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *AddWalletResetUsersLogic {
	return &AddWalletResetUsersLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *AddWalletResetUsersLogic) AddWalletResetUsers(in *ops.AddWalletResetUsersRequest) (*ops.WalletResetTask, error) {
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	for _, part := range strings.Split(in.UserIds, ";") {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		userID, err := strconv.ParseUint(value, 10, 64)
		if err != nil || userID == 0 {
			continue
		}
		if err := l.svcCtx.DB.WithContext(l.ctx).Table("wallet_reset_user").
			Clauses(clause.OnConflict{DoUpdates: clause.Assignments(map[string]any{
				"user_id": gorm.Expr("user_id"),
			})}).
			Create(map[string]any{
				"tenant_id": tenant, "user_id": userID, "created_at": gorm.Expr("NOW()"),
			}).Error; err != nil {
			return nil, err
		}
	}
	return loadWalletResetTask(l.ctx, l.svcCtx, tenant)
}
