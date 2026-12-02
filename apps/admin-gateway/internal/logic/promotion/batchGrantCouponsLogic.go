package promotion

import (
	"context"
	"fmt"
	"time"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"
	taskclient "lucky/apps/task/taskClient"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type BatchGrantCouponsLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewBatchGrantCouponsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *BatchGrantCouponsLogic {
	return &BatchGrantCouponsLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *BatchGrantCouponsLogic) BatchGrantCoupons(req *types.BatchGrantCouponsReq) (*types.BatchGrantCouponsResp, error) {
	if req.PoolEntryId == 0 {
		return nil, status.Error(codes.InvalidArgument, "poolEntryId required")
	}
	if req.PerUserCount == 0 || req.PerUserCount > 1000 {
		return nil, status.Error(codes.InvalidArgument, "perUserCount must be 1..1000")
	}
	if req.MinSpendMinor < 0 || req.MaxSpendMinor < 0 {
		return nil, status.Error(codes.InvalidArgument, "spend range cannot be negative")
	}
	if req.MaxSpendMinor > 0 && req.MaxSpendMinor < req.MinSpendMinor {
		return nil, status.Error(codes.InvalidArgument, "maxSpendMinor cannot be less than minSpendMinor")
	}
	maxUsers := int(req.MaxUsers)
	if maxUsers <= 0 {
		maxUsers = 50
	}
	if maxUsers > 200 {
		maxUsers = 200
	}
	entry, err := l.svcCtx.MarketingRpc.GetCouponPoolEntry(l.ctx, &marketing.GetCouponPoolEntryRequest{
		TenantId: uint64(req.TenantId), Id: req.PoolEntryId,
	})
	if err != nil {
		return nil, err
	}
	maxByStock := int(entry.RemainingCount) / int(req.PerUserCount)
	if maxByStock <= 0 {
		return &types.BatchGrantCouponsResp{StoppedReason: "stock_exhausted", RemainingCount: entry.RemainingCount}, nil
	}
	target := maxUsers
	if target > maxByStock {
		target = maxByStock
	}
	userIDs, err := l.listAudience(req.MinSpendMinor, req.MaxSpendMinor, target)
	if err != nil {
		return nil, err
	}
	out := &types.BatchGrantCouponsResp{
		MatchedUsers:  uint32(len(userIDs)),
		FailedUserIds: make([]uint64, 0, 20),
	}
	if len(userIDs) == 0 {
		out.StoppedReason = "no_users"
		out.RemainingCount = entry.RemainingCount
		return out, nil
	}
	if len(userIDs) >= target {
		if target < maxUsers {
			out.StoppedReason = "stock_limited"
		} else {
			out.StoppedReason = "max_users"
		}
	}
	batchID := req.RequestId
	if batchID == "" {
		batchID = fmt.Sprintf("batch-%d", time.Now().UnixNano())
	}
	for _, userID := range userIDs {
		_, grantErr := l.svcCtx.MarketingRpc.GrantCoupons(l.ctx, &marketing.GrantCouponsRequest{
			RequestId: fmt.Sprintf("%s:%d", batchID, userID), TenantId: uint64(req.TenantId),
			UserId: uint64(userID), TemplateId: uint64(entry.TemplateId), Count: req.PerUserCount,
			CustomAmountMinor: req.CustomAmountMinor,
			Source:            marketing.CouponGrantSource_COUPON_GRANT_SOURCE_CONSOLE,
			PoolEntryId:       req.PoolEntryId, IgnoreStartAt: true,
		})
		if grantErr != nil {
			out.FailedUsers++
			if len(out.FailedUserIds) < 20 {
				out.FailedUserIds = append(out.FailedUserIds, uint64(userID))
			}
			if status.Code(grantErr) == codes.ResourceExhausted {
				out.StoppedReason = "stock_exhausted"
				break
			}
			continue
		}
		out.GrantedUsers++
	}
	if latest, e := l.svcCtx.MarketingRpc.GetCouponPoolEntry(l.ctx, &marketing.GetCouponPoolEntryRequest{
		TenantId: uint64(req.TenantId), Id: req.PoolEntryId,
	}); e == nil {
		out.RemainingCount = latest.RemainingCount
	}
	return out, nil
}

func (l *BatchGrantCouponsLogic) listAudience(minSpend, maxSpend int64, limit int) ([]int64, error) {
	ids := make([]int64, 0, limit)
	var after int64
	for len(ids) < limit {
		pageSize := 100
		if remain := limit - len(ids); remain < pageSize {
			pageSize = remain
		}
		reply, err := l.svcCtx.TaskRpc.ListMemberUserIds(l.ctx, &taskclient.ListMemberUserIdsReq{
			MinSpendMinor: minSpend, MaxSpendMinor: maxSpend, AfterUserId: after, Limit: uint32(pageSize),
		})
		if err != nil {
			return nil, err
		}
		if len(reply.UserIds) == 0 {
			break
		}
		ids = append(ids, reply.UserIds...)
		if reply.NextAfterUserId == 0 {
			break
		}
		after = reply.NextAfterUserId
	}
	if len(ids) > limit {
		ids = ids[:limit]
	}
	return ids, nil
}
