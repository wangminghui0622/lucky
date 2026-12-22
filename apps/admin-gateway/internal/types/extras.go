package types

type FortuneRewardItem struct {
	Type              string `json:"type,optional"`
	Value             string `json:"value,optional"`
	Quantity          uint32 `json:"quantity,optional"`
	CustomAmountMinor int64  `json:"customAmountMinor,optional"`
	Name              string `json:"name,optional"`
	Thumbnail         string `json:"thumbnail,optional"`
	Extra             string `json:"extra,optional"`
}

type FortuneReward struct {
	Id                  uint64              `json:"id"`
	Name                string              `json:"name"`
	ExchangePoints      int64               `json:"exchangePoints"`
	DirectBuyMinor      int64               `json:"directBuyMinor"`
	Stock               int32               `json:"stock"`
	StartAtUnixMillis   int64               `json:"startAtUnixMillis"`
	EndAtUnixMillis     int64               `json:"endAtUnixMillis"`
	CashbackMinor       int64               `json:"cashbackMinor"`
	Rewards             []FortuneRewardItem `json:"rewards"`
	CoverUrl            string              `json:"coverUrl"`
	Tag                 string              `json:"tag"`
	Enabled             bool                `json:"enabled"`
	CreatedAtUnixMillis uint64              `json:"createdAtUnixMillis"`
	UpdatedAtUnixMillis uint64              `json:"updatedAtUnixMillis"`
}

type FortuneRewardListResp struct {
	Items []FortuneReward `json:"items"`
	Total uint64          `json:"total"`
}

type FortuneRewardUpsertReq struct {
	Id                uint64              `path:"id,optional"`
	RequestId         string              `header:"X-Request-Id,optional"`
	Name              string              `json:"name"`
	ExchangePoints    int64               `json:"exchangePoints,optional"`
	DirectBuyMinor    int64               `json:"directBuyMinor,optional"`
	Stock             int32               `json:"stock,optional"`
	StartAtUnixMillis int64               `json:"startAtUnixMillis,optional"`
	EndAtUnixMillis   int64               `json:"endAtUnixMillis,optional"`
	CashbackMinor     int64               `json:"cashbackMinor,optional"`
	Rewards           []FortuneRewardItem `json:"rewards,optional"`
	CoverUrl          string              `json:"coverUrl,optional"`
	Tag               string              `json:"tag,optional"`
	Enabled           bool                `json:"enabled,optional"`
}

type HomeEntry struct {
	Id                  uint64 `json:"id"`
	Key                 string `json:"key"`
	Name                string `json:"name"`
	Icon                string `json:"icon"`
	IconUrl             string `json:"iconUrl"`
	Background          string `json:"background"`
	Action              string `json:"action"`
	Path                string `json:"path"`
	Sort                int32  `json:"sort"`
	Visible             bool   `json:"visible"`
	CreatedAtUnixMillis uint64 `json:"createdAtUnixMillis"`
	UpdatedAtUnixMillis uint64 `json:"updatedAtUnixMillis"`
}

type HomeEntryListResp struct {
	Items []HomeEntry `json:"items"`
	Total uint64      `json:"total"`
}

type HomeEntryPayload struct {
	Key        string `json:"key"`
	Name       string `json:"name"`
	Icon       string `json:"icon,optional"`
	IconUrl    string `json:"iconUrl,optional"`
	Background string `json:"background,optional"`
	Action     string `json:"action,optional"`
	Path       string `json:"path,optional"`
	Sort       int32  `json:"sort,optional"`
	Visible    *bool  `json:"visible,optional"`
}

type SaveHomeEntriesReq struct {
	Items []HomeEntryPayload `json:"items"`
}

type BoxDetailEntry struct {
	EntryId     string `json:"entryId"`
	Name        string `json:"name"`
	Weight      int32  `json:"weight"`
	Quantity    int32  `json:"quantity"`
	Remaining   int32  `json:"remaining"`
	IsPrize     bool   `json:"isPrize"`
	Probability string `json:"probability"`
}

type BoxDetail struct {
	BoxId       string           `json:"boxId"`
	BoxName     string           `json:"boxName"`
	Price       string           `json:"price"`
	Description string           `json:"description"`
	SoldOut     bool             `json:"soldOut"`
	Entries     []BoxDetailEntry `json:"entries"`
}

type BoxLuckyAssignReq struct {
	ConfigId   int64  `path:"configId"`
	PrizeIndex int32  `json:"prizeIndex"`
	UserId     string `json:"userId"`
}

type BoxLuckyAssignResp struct {
	Status string `json:"status"`
}

type PoolVersionView struct {
	PoolId                string           `json:"poolId"`
	Version               string           `json:"version"`
	Status                string           `json:"status"`
	BoxName               string           `json:"boxName"`
	Price                 string           `json:"price"`
	Description           string           `json:"description"`
	Entries               []BoxDetailEntry `json:"entries"`
	ConfigHash            string           `json:"configHash"`
	PublishedAtUnixMillis string           `json:"publishedAtUnixMillis"`
}

type UserProfitCurveReq struct {
	UserId   uint64 `path:"userId"`
	TenantId uint64 `form:"tenantId,optional"`
	Grain    int32  `form:"grain,optional"`
	From     string `form:"from,optional"`
	To       string `form:"to,optional"`
}

type UserProfitCurvePointResp struct {
	BucketStart    string `json:"bucketStart"`
	SpendMinor     string `json:"spendMinor"`
	AwardCostMinor string `json:"awardCostMinor"`
	ProfitMinor    string `json:"profitMinor"`
	Currency       string `json:"currency"`
}

type UserProfitCurveResp struct {
	Points    []UserProfitCurvePointResp `json:"points"`
	DataReady bool                       `json:"dataReady"`
}

type StoredRefundMismatchResp struct {
	OrderNo      string   `json:"orderNo"`
	UserId       string   `json:"userId"`
	AmountFen    int64    `json:"amountFen"`
	StoredStatus int32    `json:"storedStatus"`
	TaskStatus   int32    `json:"taskStatus"`
	WalletNetFen int64    `json:"walletNetFen"`
	IssueCodes   []string `json:"issueCodes"`
	Issues       []string `json:"issues"`
}

type StoredRefundReconciliationSummaryResp struct {
	StoredCount             int64 `json:"storedCount"`
	StoredAmountFen         int64 `json:"storedAmountFen"`
	SuccessCount            int64 `json:"successCount"`
	SuccessAmountFen        int64 `json:"successAmountFen"`
	ProcessingCount         int64 `json:"processingCount"`
	FailedCount             int64 `json:"failedCount"`
	TaskCount               int64 `json:"taskCount"`
	PaymentSettledCount     int64 `json:"paymentSettledCount"`
	PaymentSettledAmountFen int64 `json:"paymentSettledAmountFen"`
	WalletDebitAmountFen    int64 `json:"walletDebitAmountFen"`
	WalletRevertAmountFen   int64 `json:"walletRevertAmountFen"`
	WalletNetAmountFen      int64 `json:"walletNetAmountFen"`
	MismatchCount           int64 `json:"mismatchCount"`
}

type StoredRefundReconciliationResp struct {
	CheckedAtUnixMillis int64                                 `json:"checkedAtUnixMillis"`
	Summary             StoredRefundReconciliationSummaryResp `json:"summary"`
	Mismatches          []StoredRefundMismatchResp            `json:"mismatches"`
}
