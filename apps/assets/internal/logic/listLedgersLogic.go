package logic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lucky/apps/assets/assets"
	"lucky/apps/assets/internal/svc"
	"lucky/pkg/utils/tenantctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListLedgersLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListLedgersLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListLedgersLogic {
	return &ListLedgersLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ListLedgersLogic) ListLedgers(in *assets.ListLedgersRequest) (*assets.ListLedgersResponse, error) {
	if in.UserId <= 0 {
		return nil, status.Error(codes.InvalidArgument, "user_id is required")
	}
	tenant, err := tenantctx.FromContext(l.ctx)
	if err != nil || tenant <= 0 {
		return nil, status.Error(codes.Unauthenticated, "tenant_id missing")
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 100 {
		pageSize = 100
	}
	offset := 0
	if token := strings.TrimSpace(in.PageToken); token != "" {
		if parsed, err := strconv.Atoi(token); err == nil && parsed >= 0 {
			offset = parsed
		}
	}
	var rows []struct {
		LedgerNo     string    `gorm:"column:ledger_no"`
		RequestID    string    `gorm:"column:request_id"`
		UserID       int64     `gorm:"column:user_id"`
		WalletKind   int32     `gorm:"column:wallet_kind"`
		AmountFen    int64     `gorm:"column:amount_fen"`
		Direction    int32     `gorm:"column:direction"`
		BalanceAfter int64     `gorm:"column:balance_after"`
		BizType      string    `gorm:"column:biz_type"`
		BizID        string    `gorm:"column:biz_id"`
		CreatedAt    time.Time `gorm:"column:created_at"`
	}
	if err := l.svcCtx.DB.WithContext(l.ctx).Table("wallet_ledgers").
		Select("ledger_no, request_id, user_id, wallet_kind, amount_fen, direction, balance_after, biz_type, biz_id, created_at").
		Where("tenant_id = ? AND user_id = ?", tenant, in.UserId).
		Order("id DESC").Limit(pageSize + 1).Offset(offset).Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}
	nextToken := ""
	if len(rows) > pageSize {
		rows = rows[:pageSize]
		nextToken = strconv.Itoa(offset + pageSize)
	}
	out := &assets.ListLedgersResponse{Ledgers: make([]*assets.Ledger, 0, len(rows)), NextPageToken: nextToken}
	for _, row := range rows {
		out.Ledgers = append(out.Ledgers, &assets.Ledger{
			LedgerNo: row.LedgerNo, RequestId: row.RequestID, UserId: row.UserID,
			WalletKind: assets.WalletKind(row.WalletKind), AmountFen: row.AmountFen,
			Direction: row.Direction, BalanceAfter: row.BalanceAfter, BizType: row.BizType,
			BizId: row.BizID, CreatedAt: row.CreatedAt.Unix(),
		})
	}
	return out, nil
}
