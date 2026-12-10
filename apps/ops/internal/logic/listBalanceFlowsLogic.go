package logic

import (
	"context"
	"strconv"
	"strings"
	"time"

	"lucky/apps/ops/internal/svc"
	"lucky/apps/ops/ops"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type ListBalanceFlowsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListBalanceFlowsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListBalanceFlowsLogic {
	return &ListBalanceFlowsLogic{ctx: ctx, svcCtx: svcCtx, Logger: logx.WithContext(ctx)}
}

type balanceFlowRow struct {
	ID                uint64    `gorm:"column:id"`
	LedgerNo          string    `gorm:"column:ledger_no"`
	CreatedAt         time.Time `gorm:"column:created_at"`
	CompletedAt       time.Time `gorm:"column:completed_at"`
	UserID            uint64    `gorm:"column:user_id"`
	Nickname          string    `gorm:"column:nickname"`
	Project           string    `gorm:"column:project"`
	ProjectName       string    `gorm:"column:project_name"`
	ThirdPartyOrderID string    `gorm:"column:third_party_order_id"`
	WalletKind        int32     `gorm:"column:wallet_kind"`
	AmountFen         int64     `gorm:"column:amount_fen"`
	Direction         int32     `gorm:"column:direction"`
	BalanceAfter      int64     `gorm:"column:balance_after"`
	Remark            string    `gorm:"column:remark"`
}

func (l *ListBalanceFlowsLogic) ListBalanceFlows(in *ops.ListBalanceFlowsRequest) (*ops.ListBalanceFlowsReply, error) {
	if in == nil {
		return nil, status.Error(codes.InvalidArgument, "request is required")
	}
	tenant := in.TenantId
	if tenant == 0 {
		tenant = authzTenant(l.ctx)
	}
	project := strings.ToLower(strings.TrimSpace(in.Project))
	switch project {
	case "", "gashapon", "infinite", "match", "campaign", "recharge", "other":
	default:
		return nil, status.Error(codes.InvalidArgument, "invalid project")
	}

	where := []string{"l.tenant_id=?"}
	args := []any{tenant}
	if in.StartAtUnixMillis > 0 {
		where = append(where, "l.created_at>=?")
		args = append(args, time.UnixMilli(in.StartAtUnixMillis))
	}
	if in.EndAtUnixMillis > 0 {
		where = append(where, "l.created_at<=?")
		args = append(args, time.UnixMilli(in.EndAtUnixMillis))
	}
	if userID := strings.TrimSpace(in.UserId); userID != "" {
		if parsed, err := strconv.ParseUint(userID, 10, 64); err == nil {
			where = append(where, "l.user_id=?")
			args = append(args, parsed)
		} else {
			where = append(where, "u.public_id=?")
			args = append(args, userID)
		}
	}
	if in.PhoneUserId > 0 {
		where = append(where, "l.user_id=?")
		args = append(args, in.PhoneUserId)
	}
	if nickname := strings.TrimSpace(in.Nickname); nickname != "" {
		where = append(where, "u.nickname LIKE ?")
		args = append(args, "%"+nickname+"%")
	}
	if userType := strings.TrimSpace(in.UserType); userType != "" {
		where = append(where, "pr.identity=?")
		args = append(args, userType)
	}
	if in.WalletKind > 0 {
		where = append(where, "l.wallet_kind=?")
		args = append(args, in.WalletKind)
	}
	if in.Direction > 0 {
		where = append(where, "l.direction=?")
		args = append(args, in.Direction)
	}
	if in.HasMinAmount {
		where = append(where, "l.amount_fen>=?")
		args = append(args, in.MinAmountFen)
	}
	if in.HasMaxAmount {
		where = append(where, "l.amount_fen<=?")
		args = append(args, in.MaxAmountFen)
	}

	inner := balanceFlowInnerSQL + " WHERE " + strings.Join(where, " AND ")
	outerWhere := []string{"1=1"}
	outerArgs := make([]any, 0, 2)
	if project != "" {
		outerWhere = append(outerWhere, "x.project=?")
		outerArgs = append(outerArgs, project)
	}
	if projectName := strings.TrimSpace(in.ProjectName); projectName != "" {
		outerWhere = append(outerWhere, "x.project_name LIKE ?")
		outerArgs = append(outerArgs, "%"+projectName+"%")
	}
	outerWhereSQL := " WHERE " + strings.Join(outerWhere, " AND ")

	var summary struct {
		Total          int64 `gorm:"column:total"`
		TotalAmountFen int64 `gorm:"column:total_amount_fen"`
	}
	summaryQuery := `SELECT COUNT(*) AS total, COALESCE(SUM(x.amount_fen),0) AS total_amount_fen
		FROM (` + inner + `) x` + outerWhereSQL
	summaryArgs := append(append([]any{}, args...), outerArgs...)
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(summaryQuery, summaryArgs...).Scan(&summary).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	page := int(in.Page)
	if page <= 0 {
		page = 1
	}
	pageSize := int(in.PageSize)
	if pageSize <= 0 {
		pageSize = 20
	}
	if pageSize > 500 {
		pageSize = 500
	}
	rowsQuery := `SELECT x.id, x.ledger_no, x.created_at, x.completed_at, x.user_id, x.nickname,
		x.project, x.project_name, x.third_party_order_id, x.wallet_kind, x.amount_fen,
		x.direction, x.balance_after, x.remark
		FROM (` + inner + `) x` + outerWhereSQL + `
		ORDER BY x.created_at DESC, x.id DESC
		LIMIT ? OFFSET ?`
	rowsArgs := append(append([]any{}, args...), outerArgs...)
	rowsArgs = append(rowsArgs, pageSize, (page-1)*pageSize)
	var rows []balanceFlowRow
	if err := l.svcCtx.DB.WithContext(l.ctx).Raw(rowsQuery, rowsArgs...).Scan(&rows).Error; err != nil {
		return nil, status.Error(codes.Internal, err.Error())
	}

	out := &ops.ListBalanceFlowsReply{
		Items: make([]*ops.BalanceFlowItem, 0, len(rows)),
		Total: uint64(summary.Total), TotalAmountFen: summary.TotalAmountFen,
	}
	for _, row := range rows {
		rechargeTarget := ""
		if row.Project == "recharge" {
			rechargeTarget = walletKindLabel(row.WalletKind)
		}
		out.Items = append(out.Items, &ops.BalanceFlowItem{
			Id: row.ID, LedgerNo: row.LedgerNo,
			CreatedAtUnixMillis: row.CreatedAt.UnixMilli(), CompletedAtUnixMillis: row.CompletedAt.UnixMilli(),
			UserId: row.UserID, Nickname: row.Nickname, Project: row.Project, ProjectName: row.ProjectName,
			ThirdPartyOrderId: row.ThirdPartyOrderID, RechargeTarget: rechargeTarget,
			BalanceBeforeFen: row.BalanceAfter - row.AmountFen, BalanceAfterFen: row.BalanceAfter,
			AmountFen: row.AmountFen, WalletKind: row.WalletKind, Direction: row.Direction, Remark: row.Remark,
		})
	}
	return out, nil
}

func walletKindLabel(kind int32) string {
	switch kind {
	case 1:
		return "余额"
	case 2:
		return "吉豆"
	case 3:
		return "积分"
	case 4:
		return "吉祥值"
	case 5:
		return "吉祥币"
	default:
		return ""
	}
}

const balanceFlowInnerSQL = `
SELECT
  l.id AS id,
  l.ledger_no AS ledger_no,
  l.created_at AS created_at,
  COALESCE(po.paid_at, l.created_at) AS completed_at,
  l.user_id AS user_id,
  COALESCE(u.nickname,'') AS nickname,
  l.wallet_kind AS wallet_kind,
  l.amount_fen AS amount_fen,
  l.direction AS direction,
  l.balance_after AS balance_after,
  CASE
    WHEN l.biz_type IN ('trade','trade_loyalty','gacha_prize') THEN 'gashapon'
    WHEN l.biz_type IN ('infinite','infinite_loyalty','infinite_prize') THEN 'infinite'
    WHEN l.biz_type IN ('match','match_loyalty','match_prize','match_king','match_champion') THEN 'match'
    WHEN l.biz_type='campaign_prize' THEN 'campaign'
    WHEN l.biz_type='mock_recharge' THEN 'recharge'
    ELSE 'other'
  END AS project,
  COALESCE(gp.name, ip.name, mp.name, mp2.name, gp2.name, ip2.name, mp3.name, mp5.name, mp4.name, '') AS project_name,
  COALESCE(po.provider_order_id,'') AS third_party_order_id,
  CASE
    WHEN l.biz_type='gacha_prize' THEN '抽赏奖励'
    WHEN l.biz_type='infinite_prize' THEN '开箱奖励'
    WHEN l.biz_type='match_prize' THEN '对对碰奖励'
    WHEN l.biz_type='match_king' THEN '吉王收益'
    WHEN l.biz_type='match_champion' THEN '冠军收益（历史）'
    WHEN l.biz_type='campaign_prize' THEN '活动奖励'
    WHEN l.biz_type='mock_recharge' THEN '充值'
    WHEN l.biz_type='trade' THEN '抽赏冻结'
    WHEN l.biz_type='infinite' THEN '无限赏冻结'
    WHEN l.biz_type='match' THEN '对对碰冻结'
    WHEN l.biz_type IN ('trade_loyalty','infinite_loyalty','match_loyalty') THEN '积分抵扣冻结'
    WHEN l.direction=4 THEN '解冻'
    WHEN l.direction=5 THEN '扣款'
    ELSE l.biz_type
  END AS remark
FROM gacha_assets.wallet_ledgers l
LEFT JOIN gacha_identity.user_users u ON u.tenant_id=l.tenant_id AND u.id=l.user_id
LEFT JOIN gacha_identity.user_profiles pr ON pr.tenant_id=l.tenant_id AND pr.user_id=l.user_id
LEFT JOIN gacha_trade.orders o
  ON o.tenant_id=l.tenant_id AND o.request_id=l.biz_id
 AND l.biz_type IN ('trade','trade_loyalty','infinite','infinite_loyalty')
LEFT JOIN gacha_play.gashapon_pools gp ON gp.tenant_id=l.tenant_id AND gp.id=o.pool_id AND o.mode=1
LEFT JOIN gacha_play.infinite_pools ip ON ip.tenant_id=l.tenant_id AND ip.id=o.pool_id AND o.mode=2
LEFT JOIN gacha_play.match_pools mp ON mp.tenant_id=l.tenant_id AND mp.id=o.pool_id AND o.mode=3
LEFT JOIN gacha_play.match_pools mp2
  ON mp2.tenant_id=l.tenant_id AND l.biz_type IN ('match','match_loyalty')
 AND mp2.id=CAST(l.biz_id AS UNSIGNED)
LEFT JOIN gacha_play.gashapon_pools gp2
  ON l.biz_type='gacha_prize' AND gp2.tenant_id=l.tenant_id
 AND gp2.id=(SELECT a.pool_id FROM gacha_play.gashapon_awards a
             WHERE a.tenant_id=l.tenant_id AND a.request_id=l.biz_id LIMIT 1)
LEFT JOIN gacha_play.infinite_pools ip2
  ON l.biz_type='infinite_prize' AND ip2.tenant_id=l.tenant_id
 AND ip2.id=(SELECT a.pool_id FROM gacha_play.infinite_awards a
             WHERE a.tenant_id=l.tenant_id AND a.request_id=l.biz_id LIMIT 1)
LEFT JOIN gacha_play.match_pools mp3
  ON l.biz_type='match_prize' AND mp3.tenant_id=l.tenant_id
 AND mp3.id=(SELECT a.pool_id FROM gacha_play.match_awards a
             WHERE a.tenant_id=l.tenant_id AND a.request_id=l.biz_id LIMIT 1)
LEFT JOIN gacha_play.match_king_reigns mkr
  ON mkr.tenant_id=l.tenant_id AND l.biz_type='match_king'
 AND mkr.id=CAST(l.biz_id AS UNSIGNED)
LEFT JOIN gacha_play.match_pools mp5 ON mp5.tenant_id=l.tenant_id AND mp5.id=mkr.pool_id
LEFT JOIN gacha_play.match_champion_payouts mcp
  ON mcp.tenant_id=l.tenant_id AND l.biz_type='match_champion'
 AND mcp.id=CAST(l.biz_id AS UNSIGNED)
LEFT JOIN gacha_play.match_pools mp4 ON mp4.tenant_id=l.tenant_id AND mp4.id=mcp.pool_id
LEFT JOIN gacha_assets.payment_orders po ON po.tenant_id=l.tenant_id AND po.request_id=l.request_id
`
