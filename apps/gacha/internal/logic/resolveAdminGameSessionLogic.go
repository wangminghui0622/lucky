package logic

import (
	"context"
	"encoding/json"
	"time"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/match"
	"lucky/apps/gacha/internal/svc"
	matchpb "lucky/apps/gacha/match"
	"lucky/pkg/utils/gamekit"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

const (
	sessionActionReleaseUnpaid = "release_unpaid"
	sessionActionSkipMatch     = "skip_match"
)

type ResolveAdminGameSessionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewResolveAdminGameSessionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ResolveAdminGameSessionLogic {
	return &ResolveAdminGameSessionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ResolveAdminGameSession 提供受限的后台补偿：
//   - 吉祥赏：只释放未支付且仍是 RESERVED 的订单，已支付订单必须走人工退款。
//   - 对对碰：只跳过未终结的会话，不涉及资金。
//   - 无限赏：订单已落最终状态，不做自动补偿。
func (l *ResolveAdminGameSessionLogic) ResolveAdminGameSession(in *gacha.ResolveAdminGameSessionRequest) (*gacha.ResolveAdminGameSessionResponse, error) {
	store := gamekit.NewSessionStore(l.svcCtx.DB)
	session, err := store.GetByID(l.ctx, in.SessionId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	changed := false
	switch session.Mode {
	case "gashapon":
		if in.Action != sessionActionReleaseUnpaid {
			return nil, status.Error(codes.InvalidArgument, "gashapon 仅支持 release_unpaid")
		}
		if session.State != 0 && session.State != 1 {
			return nil, status.Error(codes.FailedPrecondition, "只有未开奖订单可以释放")
		}
		var blob struct {
			PaymentID string `json:"paymentId"`
		}
		if err := json.Unmarshal(session.Blob, &blob); err != nil {
			return nil, status.Error(codes.FailedPrecondition, "订单快照无法解析")
		}
		if blob.PaymentID != "" {
			return nil, status.Error(codes.FailedPrecondition, "订单已支付，需要人工退款")
		}
		if _, err := l.svcCtx.Store.Release(l.ctx, session.RequestID, "admin release unpaid order"); err != nil {
			return nil, mapError(l.ctx, err)
		}
		changed = true
	case "match":
		if in.Action != sessionActionSkipMatch {
			return nil, status.Error(codes.InvalidArgument, "对对碰仅支持 skip_match")
		}
		if gamekit.IsTerminalSessionState(session.Mode, session.State) {
			return nil, status.Error(codes.FailedPrecondition, "会话已结束")
		}
		var blob struct {
			SessionID int64 `json:"sessionId"`
		}
		if err := json.Unmarshal(session.Blob, &blob); err != nil || blob.SessionID <= 0 {
			return nil, status.Error(codes.FailedPrecondition, "会话快照无法解析")
		}
		matchServer := match.NewServer(l.svcCtx.DB)
		if _, err := matchServer.SkipMatch(l.ctx, &matchpb.SkipMatchRequest{
			SessionId: blob.SessionID,
			UserId:    session.UserID,
		}); err != nil {
			return nil, err
		}
		changed = true
	default:
		return nil, status.Error(codes.Unimplemented, "该玩法暂不支持后台补偿")
	}
	updated, err := store.GetByID(l.ctx, in.SessionId)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.ResolveAdminGameSessionResponse{
		Session: toAdminGameSession(updated, time.Now().Add(-30*time.Minute), false),
		Changed: changed,
	}, nil
}
