package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
	"gorm.io/gorm"
)

type VoidAdminPoolsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewVoidAdminPoolsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *VoidAdminPoolsLogic {
	return &VoidAdminPoolsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

func (l *VoidAdminPoolsLogic) VoidAdminPools(in *gacha.VoidAdminPoolsRequest) (*gacha.VoidAdminPoolsResponse, error) {
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil || tenant <= 0 {
		return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	voided := int64(0)
	err = l.svcCtx.DB.WithContext(l.ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range in.Pools {
			if item.PoolId <= 0 {
				continue
			}
			ok, err := voidAdminPool(tx, tenant, item.PoolId, item.Mode)
			if err != nil {
				return err
			}
			if ok {
				voided++
			}
		}
		return nil
	})
	if err != nil {
		return nil, status.Error(codes.Internal, "作废赏池失败")
	}
	return &gacha.VoidAdminPoolsResponse{Voided: voided}, nil
}

func voidAdminPool(tx *gorm.DB, tenant, poolID int64, mode string) (bool, error) {
	var table string
	var voidStatus int32
	switch mode {
	case "gashapon":
		table, voidStatus = "gashapon_pools", gashaponPoolVoidStatus
	case "box":
		table, voidStatus = "infinite_pools", infinitePoolVoidStatus
	case "memorymatch":
		table, voidStatus = "match_pools", matchPoolVoidStatus
	default:
		return false, nil
	}
	res := tx.Exec("UPDATE "+table+" SET status=?, version=version+1, updated_at=NOW() WHERE tenant_id=? AND id=? AND status<>?",
		voidStatus, tenant, poolID, voidStatus)
	if res.Error != nil {
		return false, res.Error
	}
	return res.RowsAffected > 0, nil
}
