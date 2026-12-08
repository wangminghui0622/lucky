package customer

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/google/uuid"
	"github.com/zeromicro/go-zero/core/logx"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/assets/assets"
	"lucky/apps/identity/identity"
	"lucky/pkg/utils/tenantctx"
)

type CustomerLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewCustomerLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CustomerLogic {
	return &CustomerLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func adminTenant(ctx context.Context) int64 {
	if tenant, err := tenantctx.FromContext(ctx); err == nil && tenant > 0 {
		return tenant
	}
	return 1
}

func toConsoleUser(item *identity.ConsoleUser) types.ConsoleUser {
	if item == nil {
		return types.ConsoleUser{}
	}
	return types.ConsoleUser{
		UserId: item.UserId, PublicUserId: item.PublicUserId, Username: item.Username,
		Nickname: item.Nickname, Phone: item.Phone, AvatarUrl: item.AvatarUrl, Status: item.Status,
		LuckyDisplay: item.LuckyDisplay, RegisterIp: item.RegisterIp, RegisterDevice: item.RegisterDevice,
		RebateRate: item.RebateRate, Identity: item.Identity, ParentUserId: item.ParentUserId,
		ReissueLuckPoints: item.ReissueLuckPoints, CreatedAtUnixMillis: item.CreatedAtUnixMillis,
		UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
	}
}

func (l *CustomerLogic) List(req *types.ListUsersReq) (*types.ListUsersResp, error) {
	resp, err := l.svcCtx.IdentityRpc.ListConsoleUsers(l.ctx, &identity.ListConsoleUsersReq{
		TenantId: adminTenant(l.ctx), Keyword: req.Keyword, Phone: req.Phone,
		Identity: req.Identity, Status: req.Status, Page: uint32(req.Page), PageSize: uint32(req.PageSize),
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListUsersResp{Items: make([]types.ConsoleUser, 0, len(resp.Items)), Total: resp.Total}
	for _, item := range resp.Items {
		out.Items = append(out.Items, toConsoleUser(item))
	}
	return out, nil
}

func (l *CustomerLogic) Get(userID int64) (*types.ConsoleUser, error) {
	resp, err := l.svcCtx.IdentityRpc.GetConsoleUser(l.ctx, &identity.GetConsoleUserReq{TenantId: adminTenant(l.ctx), UserId: userID})
	if err != nil {
		return nil, err
	}
	item := toConsoleUser(resp)
	return &item, nil
}

func (l *CustomerLogic) Create(req *types.CreateConsoleUserReq) (*types.ConsoleUser, error) {
	resp, err := l.svcCtx.IdentityRpc.CreateConsoleUser(l.ctx, &identity.CreateConsoleUserReq{
		TenantId: adminTenant(l.ctx), Nickname: req.Nickname, Phone: req.Phone,
		AvatarUrl: req.AvatarUrl, RebateRate: req.RebateRate, Identity: req.Identity,
	})
	if err != nil {
		return nil, err
	}
	item := toConsoleUser(resp)
	return &item, nil
}

func (l *CustomerLogic) Update(req *types.UpdateConsoleUserReq) (*types.ConsoleUser, error) {
	resp, err := l.svcCtx.IdentityRpc.UpdateConsoleUser(l.ctx, &identity.UpdateConsoleUserReq{
		TenantId: adminTenant(l.ctx), UserId: req.UserId, Nickname: req.Nickname, Status: req.Status,
		LuckyDisplay: req.LuckyDisplay, ParentUserId: req.ParentUserId, ReissueLuckPoints: req.ReissueLuckPoints,
		AvatarUrl: req.AvatarUrl, RebateRate: req.RebateRate, Identity: req.Identity,
	})
	if err != nil {
		return nil, err
	}
	item := toConsoleUser(resp)
	return &item, nil
}

func (l *CustomerLogic) GetFinance(userID int64) (*types.UserFinance, error) {
	resp, err := l.svcCtx.IdentityRpc.GetUserFinance(l.ctx, &identity.GetUserFinanceReq{TenantId: adminTenant(l.ctx), UserId: userID})
	if err != nil {
		return nil, err
	}
	enabled := map[int32]bool{1: true, 2: true, 3: true, 4: true, 5: true}
	for _, wallet := range resp.Wallets {
		if wallet != nil {
			enabled[wallet.Kind] = wallet.Enabled
		}
	}
	out := &types.UserFinance{
		UserId: resp.UserId, RefundLimitFen: resp.RefundLimitFen, RefundLimitCount: resp.RefundLimitCount,
		EffectiveLimitFen: resp.EffectiveLimitFen, EffectiveLimitCount: resp.EffectiveLimitCount,
		Wallets: make([]types.WalletSetting, 0, 5),
	}
	for kind := int32(1); kind <= 5; kind++ {
		balance, err := l.walletBalance(userID, kind)
		if err != nil {
			return nil, err
		}
		out.Wallets = append(out.Wallets, types.WalletSetting{Kind: kind, Enabled: enabled[kind], Balance: balance})
	}
	return out, nil
}

func (l *CustomerLogic) Recharge(req *types.RechargeUserFinanceReq) (*types.RechargeUserFinanceResp, error) {
	amount, err := parseCreditAmount(req.Kind, req.Amount)
	if err != nil {
		return nil, err
	}
	requestID := requestIDWithScope("admin-recharge", req.RequestId)
	remark := strings.TrimSpace(req.Remark)
	if remark == "" {
		remark = "管理后台充值"
	}
	if _, err := l.svcCtx.AssetsRpc.Credit(l.ctx, &assets.CreditRequest{
		RequestId: requestID, UserId: req.UserId, WalletKind: assets.WalletKind(req.Kind),
		AmountFen: amount, BizType: "admin_recharge", BizId: requestID, Remark: remark,
	}); err != nil {
		return nil, err
	}
	balance, err := l.walletBalance(req.UserId, req.Kind)
	if err != nil {
		return nil, err
	}
	return &types.RechargeUserFinanceResp{Balance: balance}, nil
}

func (l *CustomerLogic) RefundBeans(req *types.RefundUserBeansReq) (*types.RefundUserBeansResp, error) {
	amount, err := parsePositiveInteger(req.Amount)
	if err != nil {
		return nil, err
	}
	requestID := requestIDWithScope("admin-refund-beans", req.RequestId)
	if _, err := l.svcCtx.AssetsRpc.Credit(l.ctx, &assets.CreditRequest{
		RequestId: requestID, UserId: req.UserId, WalletKind: assets.WalletKind_WALLET_KIND_BONUS,
		AmountFen: amount, BizType: "admin_refund_beans", BizId: requestID, Remark: "退还吉豆",
	}); err != nil {
		return nil, err
	}
	balance, err := l.walletBalance(req.UserId, int32(assets.WalletKind_WALLET_KIND_BONUS))
	if err != nil {
		return nil, err
	}
	return &types.RefundUserBeansResp{Ok: true, Balance: balance}, nil
}

func (l *CustomerLogic) walletBalance(userID int64, kind int32) (string, error) {
	resp, err := l.svcCtx.AssetsRpc.GetWallet(l.ctx, &assets.GetWalletRequest{
		UserId: userID, WalletKind: assets.WalletKind(kind),
	})
	if err != nil {
		return "", err
	}
	if resp.Wallet == nil {
		return "0", nil
	}
	return walletBalanceText(kind, resp.Wallet.AvailableFen), nil
}

func walletBalanceText(kind int32, availableFen int64) string {
	if kind != 1 {
		return strconv.FormatInt(availableFen, 10)
	}
	sign := ""
	if availableFen < 0 {
		sign = "-"
		availableFen = -availableFen
	}
	return fmt.Sprintf("%s%d.%02d", sign, availableFen/100, availableFen%100)
}

func requestIDWithScope(scope, raw string) string {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		raw = uuid.NewString()
	}
	return scope + ":" + raw
}

func parseCreditAmount(kind int32, raw string) (int64, error) {
	if kind == 1 {
		return parseYuanToFen(raw)
	}
	return parsePositiveInteger(raw)
}

func parseYuanToFen(raw string) (int64, error) {
	raw = strings.ReplaceAll(strings.TrimSpace(raw), ",", "")
	parts := strings.Split(raw, ".")
	if len(parts) > 2 {
		return 0, fmt.Errorf("金额格式不正确")
	}
	intPart := parts[0]
	if intPart == "" {
		intPart = "0"
	}
	for _, r := range intPart {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("金额格式不正确")
		}
	}
	frac := ""
	if len(parts) == 2 {
		frac = parts[1]
	}
	if len(frac) > 2 {
		return 0, fmt.Errorf("金额最多支持两位小数")
	}
	for _, r := range frac {
		if r < '0' || r > '9' {
			return 0, fmt.Errorf("金额格式不正确")
		}
	}
	for len(frac) < 2 {
		frac += "0"
	}
	yuan, err := strconv.ParseInt(intPart, 10, 64)
	if err != nil || yuan > 10_000_000 {
		return 0, fmt.Errorf("金额超出范围")
	}
	fen, _ := strconv.ParseInt(frac, 10, 64)
	amount := yuan*100 + fen
	if amount <= 0 {
		return 0, fmt.Errorf("金额必须大于 0")
	}
	return amount, nil
}

func parsePositiveInteger(raw string) (int64, error) {
	raw = strings.ReplaceAll(strings.TrimSpace(raw), ",", "")
	value, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || value <= 0 {
		return 0, fmt.Errorf("数量必须为正整数")
	}
	return value, nil
}

func (l *CustomerLogic) UpdateFinance(req *types.UpdateUserFinanceReq) (*types.UserFinance, error) {
	wallets := make([]*identity.WalletSetting, 0, len(req.Wallets))
	for _, wallet := range req.Wallets {
		wallets = append(wallets, &identity.WalletSetting{Kind: wallet.Kind, Enabled: wallet.Enabled, Balance: wallet.Balance})
	}
	if _, err := l.svcCtx.IdentityRpc.UpdateUserFinance(l.ctx, &identity.UpdateUserFinanceReq{
		TenantId: adminTenant(l.ctx), UserId: req.UserId, Wallets: wallets,
		RefundLimitFen: req.RefundLimitFen, RefundLimitCount: req.RefundLimitCount,
	}); err != nil {
		return nil, err
	}
	return l.GetFinance(req.UserId)
}

func (l *CustomerLogic) Bindings(userID int64) (*types.UserBindings, error) {
	resp, err := l.svcCtx.IdentityRpc.GetUserBindings(l.ctx, &identity.GetUserBindingsReq{TenantId: adminTenant(l.ctx), UserId: userID})
	if err != nil {
		return nil, err
	}
	out := &types.UserBindings{
		Payments:  make([]types.PaymentBinding, 0, len(resp.Payments)),
		Realnames: make([]types.RealnameBinding, 0, len(resp.Realnames)),
	}
	for _, item := range resp.Payments {
		out.Payments = append(out.Payments, types.PaymentBinding{
			Id: item.Id, CreatedAtUnixMillis: item.CreatedAtUnixMillis, UserId: item.UserId,
			Name: item.Name, PaymentAccount: item.PaymentAccount,
		})
	}
	for _, item := range resp.Realnames {
		out.Realnames = append(out.Realnames, types.RealnameBinding{
			Id: item.Id, CreatedAtUnixMillis: item.CreatedAtUnixMillis, UserId: item.UserId,
			Name: item.Name, IdCard: item.IdCard, Phone: item.Phone,
		})
	}
	return out, nil
}

func (l *CustomerLogic) ResetBinding(userID int64, kind string) error {
	_, err := l.svcCtx.IdentityRpc.ResetUserBindingLimit(l.ctx, &identity.ResetUserBindingLimitReq{
		TenantId: adminTenant(l.ctx), UserId: userID, Kind: kind,
	})
	return err
}
