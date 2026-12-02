package types

type ListUsersReq struct {
	Keyword  string `form:"keyword,optional"`
	Phone    string `form:"phone,optional"`
	Identity string `form:"identity,optional"`
	Status   int32  `form:"status,optional"`
	Page     int32  `form:"page,optional"`
	PageSize int32  `form:"pageSize,optional"`
}

type ConsoleUser struct {
	UserId              int64  `json:"userId"`
	PublicUserId        string `json:"publicUserId"`
	Username            string `json:"username"`
	Nickname            string `json:"nickname"`
	Phone               string `json:"phone"`
	AvatarUrl           string `json:"avatarUrl"`
	Status              int32  `json:"status"`
	LuckyDisplay        string `json:"luckyDisplay"`
	RegisterIp          string `json:"registerIp"`
	RegisterDevice      string `json:"registerDevice"`
	RebateRate          int32  `json:"rebateRate"`
	Identity            string `json:"identity"`
	ParentUserId        int64  `json:"parentUserId"`
	ReissueLuckPoints   bool   `json:"reissueLuckPoints"`
	CreatedAtUnixMillis int64  `json:"createdAtUnixMillis"`
	UpdatedAtUnixMillis int64  `json:"updatedAtUnixMillis"`
}

type ListUsersResp struct {
	Items []ConsoleUser `json:"items"`
	Total uint64        `json:"total"`
}

type UserIdReq struct {
	UserId int64 `path:"userId" validate:"gte=1"`
}

type CreateConsoleUserReq struct {
	Nickname   string `json:"nickname" validate:"required,min=1,max=32"`
	Phone      string `json:"phone,optional"`
	AvatarUrl  string `json:"avatarUrl,optional"`
	RebateRate int32  `json:"rebateRate,optional"`
	Identity   string `json:"identity,optional"`
}

type UpdateConsoleUserReq struct {
	UserId            int64  `path:"userId" validate:"gte=1"`
	Nickname          string `json:"nickname,optional"`
	Status            int32  `json:"status,optional"`
	LuckyDisplay      string `json:"luckyDisplay,optional"`
	ParentUserId      int64  `json:"parentUserId,optional"`
	ReissueLuckPoints bool   `json:"reissueLuckPoints,optional"`
	AvatarUrl         string `json:"avatarUrl,optional"`
	RebateRate        int32  `json:"rebateRate,optional"`
	Identity          string `json:"identity,optional"`
}

type WalletSetting struct {
	Kind    int32  `json:"kind"`
	Enabled bool   `json:"enabled"`
	Balance string `json:"balance"`
}

type UserFinance struct {
	UserId              int64           `json:"userId"`
	Wallets             []WalletSetting `json:"wallets"`
	RefundLimitFen      int64           `json:"refundLimitFen"`
	RefundLimitCount    int32           `json:"refundLimitCount"`
	EffectiveLimitFen   int64           `json:"effectiveLimitFen"`
	EffectiveLimitCount int32           `json:"effectiveLimitCount"`
}

type UpdateUserFinanceReq struct {
	UserId           int64           `path:"userId" validate:"gte=1"`
	Wallets          []WalletSetting `json:"wallets"`
	RefundLimitFen   int64           `json:"refundLimitFen"`
	RefundLimitCount int32           `json:"refundLimitCount"`
}

type PaymentBinding struct {
	Id                  int64  `json:"id"`
	CreatedAtUnixMillis int64  `json:"createdAtUnixMillis"`
	UserId              int64  `json:"userId"`
	Name                string `json:"name"`
	PaymentAccount      string `json:"paymentAccount"`
}

type RealnameBinding struct {
	Id                  int64  `json:"id"`
	CreatedAtUnixMillis int64  `json:"createdAtUnixMillis"`
	UserId              int64  `json:"userId"`
	Name                string `json:"name"`
	IdCard              string `json:"idCard"`
	Phone               string `json:"phone"`
}

type UserBindings struct {
	Payments  []PaymentBinding  `json:"payments"`
	Realnames []RealnameBinding `json:"realnames"`
}

type ResetBindingReq struct {
	UserId int64  `path:"userId" validate:"gte=1"`
	Kind   string `path:"kind" validate:"required,oneof=sms realname"`
}
