package identity

import (
	"context"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/identity/identity"

	"github.com/zeromicro/go-zero/core/logx"
)

type InviteLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewInviteLogic(ctx context.Context, svcCtx *svc.ServiceContext) *InviteLogic {
	return &InviteLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *InviteLogic) Info() (*types.InviteInfoResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.IdentityRpc.GetInviteInfo(l.ctx, &identity.GetInviteInfoReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	return &types.InviteInfoResp{
		Code: resp.Code, InvitedCount: resp.InvitedCount,
		RewardPoints: resp.RewardPoints, PendingPoints: resp.PendingPoints,
	}, nil
}

func (l *InviteLogic) Bind(req *types.BindInviteCodeReq) (*types.BindInviteCodeResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.IdentityRpc.BindInviteCode(l.ctx, &identity.BindInviteCodeReq{
		UserId: userID, Code: req.Code,
	})
	if err != nil {
		return nil, err
	}
	return &types.BindInviteCodeResp{Bound: resp.Bound, AlreadyBound: resp.AlreadyBound}, nil
}

func (l *InviteLogic) Records() (*types.InviteRecordListResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	resp, err := l.svcCtx.IdentityRpc.ListInviteRecords(l.ctx, &identity.ListInviteRecordsReq{UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.InviteRecordListResp{List: make([]types.InviteRecordItem, 0, len(resp.Items))}
	for _, item := range resp.Items {
		out.List = append(out.List, types.InviteRecordItem{
			InviteeUserId: item.InviteeUserId, InviteePublicId: item.InviteePublicId,
			InviteeNickname: item.InviteeNickname, RewardPoints: item.RewardPoints,
			Status: item.Status, BoundAtUnix: item.BoundAtUnix,
			RewardAtUnix: item.RewardAtUnix, ExpiresAtUnix: item.ExpiresAtUnix,
		})
	}
	return out, nil
}
