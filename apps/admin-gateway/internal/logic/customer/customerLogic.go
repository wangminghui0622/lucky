package customer

import (
	"context"

	"github.com/zeromicro/go-zero/core/logx"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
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
	out := &types.UserFinance{
		UserId: resp.UserId, RefundLimitFen: resp.RefundLimitFen, RefundLimitCount: resp.RefundLimitCount,
		EffectiveLimitFen: resp.EffectiveLimitFen, EffectiveLimitCount: resp.EffectiveLimitCount,
		Wallets: make([]types.WalletSetting, 0, len(resp.Wallets)),
	}
	for _, wallet := range resp.Wallets {
		out.Wallets = append(out.Wallets, types.WalletSetting{Kind: wallet.Kind, Enabled: wallet.Enabled, Balance: wallet.Balance})
	}
	return out, nil
}

func (l *CustomerLogic) UpdateFinance(req *types.UpdateUserFinanceReq) (*types.UserFinance, error) {
	wallets := make([]*identity.WalletSetting, 0, len(req.Wallets))
	for _, wallet := range req.Wallets {
		wallets = append(wallets, &identity.WalletSetting{Kind: wallet.Kind, Enabled: wallet.Enabled, Balance: wallet.Balance})
	}
	resp, err := l.svcCtx.IdentityRpc.UpdateUserFinance(l.ctx, &identity.UpdateUserFinanceReq{
		TenantId: adminTenant(l.ctx), UserId: req.UserId, Wallets: wallets,
		RefundLimitFen: req.RefundLimitFen, RefundLimitCount: req.RefundLimitCount,
	})
	if err != nil {
		return nil, err
	}
	out := &types.UserFinance{UserId: resp.UserId, RefundLimitFen: resp.RefundLimitFen, RefundLimitCount: resp.RefundLimitCount}
	for _, wallet := range resp.Wallets {
		out.Wallets = append(out.Wallets, types.WalletSetting{Kind: wallet.Kind, Enabled: wallet.Enabled, Balance: wallet.Balance})
	}
	return out, nil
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
