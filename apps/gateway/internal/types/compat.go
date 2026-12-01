package types

// ── C 端兼容接口（front/mini-app 当前 wire 形状）──

type CompatPrize struct {
	Kind             int32  `json:"kind"`
	Amount           string `json:"amount"`
	Points           int64  `json:"points"`
	CouponTemplateNo string `json:"couponTemplateNo"`
	CouponName       string `json:"couponName"`
	SkuId            int64  `json:"skuId,omitempty"`
	ItemName         string `json:"itemName,omitempty"`
}

type PlayPoolItem struct {
	PoolId      int64  `json:"poolId"`
	Mode        string `json:"mode"`
	Name        string `json:"name"`
	Status      int32  `json:"status"`
	PublishedAt int64  `json:"publishedAt"`
}

type PlayPoolListResp struct {
	Items []PlayPoolItem `json:"items"`
}

type GashaponPrizeItem struct {
	PrizeIndex int32       `json:"prizeIndex"`
	PrizeGrade string      `json:"prizeGrade"`
	Name       string      `json:"name"`
	Quantity   int32       `json:"quantity"`
	Weight     int32       `json:"weight"`
	IsPrize    bool        `json:"isPrize"`
	ImageUrl   string      `json:"imageUrl,omitempty"`
	Prize      CompatPrize `json:"prize"`
}

type GashaponDetailResp struct {
	ConfigId         int64               `json:"configId"`
	Name             string              `json:"name"`
	Price            string              `json:"price"`
	RemainingTickets int32               `json:"remainingTickets"`
	TotalTickets     int32               `json:"totalTickets"`
	Participants     int32               `json:"participants"`
	Status           int32               `json:"status"`
	SpecialPrizes    []any               `json:"specialPrizes"`
	Prizes           []GashaponPrizeItem `json:"prizes"`
}

type CompatBoxItem struct {
	BoxId       int64  `json:"boxId"`
	BoxName     string `json:"boxName"`
	Price       string `json:"price"`
	Description string `json:"description"`
	SoldOut     bool   `json:"soldOut"`
	CoverImage  string `json:"coverImage,omitempty"`
	CoverThumb  string `json:"coverThumb,omitempty"`
}

type CompatBoxListResp struct {
	List []CompatBoxItem `json:"list"`
}

type CompatPoolEntry struct {
	EntryId     int32  `json:"entryId"`
	Name        string `json:"name"`
	Weight      int32  `json:"weight"`
	Remaining   int32  `json:"remaining"`
	IsPrize     bool   `json:"isPrize"`
	Probability string `json:"probability"`
	PrizeGrade  string `json:"prizeGrade,omitempty"`
	ImageUrl    string `json:"imageUrl,omitempty"`
	CostFen     int64  `json:"costFen,omitempty"`
}

type CompatBoxDetailResp struct {
	BoxId       int64             `json:"boxId"`
	BoxName     string            `json:"boxName"`
	Price       string            `json:"price"`
	Description string            `json:"description"`
	SoldOut     bool              `json:"soldOut"`
	Entries     []CompatPoolEntry `json:"entries"`
	CoverImage  string            `json:"coverImage,omitempty"`
	CoverThumb  string            `json:"coverThumb,omitempty"`
}

type RollingRecentWinsResp struct {
	Wins                  []any `json:"wins"`
	HighValueThresholdFen int64 `json:"highValueThresholdFen"`
}

type CompatBuyResp struct {
	RequestId string `json:"requestId"`
	Status    string `json:"status"`
	OrderNo   string `json:"orderNo,omitempty"`
}

type CompatQuoteResp struct {
	RequestId          string `json:"requestId"`
	QuoteToken         string `json:"quoteToken"`
	Gross              string `json:"gross"`
	CouponDiscount     string `json:"couponDiscount"`
	CouponNo           string `json:"couponNo"`
	LoyaltyPointsDebit int64  `json:"loyaltyPointsDebit"`
	Loyalty            string `json:"loyalty"`
	Payable            string `json:"payable"`
	Cash               string `json:"cash"`
	LoyaltyBalance     string `json:"loyaltyBalance"`
	LoyaltyRate        int64  `json:"loyaltyRate"`
	LoyaltyMax         string `json:"loyaltyMax"`
}

type CompatDrawRecordItem struct {
	RecordId  int64  `json:"recordId"`
	RequestId string `json:"requestId"`
	BoxId     int64  `json:"boxId"`
	BoxName   string `json:"boxName"`
	EntryName string `json:"entryName"`
	IsPrize   bool   `json:"isPrize"`
	Price     string `json:"price"`
	CreatedAt int64  `json:"createdAt"`
	OrderNo   string `json:"orderNo,omitempty"`
}

type CompatDrawRecordsResp struct {
	List  []CompatDrawRecordItem `json:"list"`
	Total int64                  `json:"total"`
}

type CompatGashaponEntry struct {
	Name    string `json:"name"`
	IsPrize bool   `json:"isPrize"`
}

type CompatGashaponRecordItem struct {
	RecordId  int64                 `json:"recordId"`
	RequestId string                `json:"requestId"`
	ConfigId  int64                 `json:"configId"`
	Count     int32                 `json:"count"`
	Entries   []CompatGashaponEntry `json:"entries"`
	Price     string                `json:"price"`
	Status    int32                 `json:"status"`
	CreatedAt int64                 `json:"createdAt"`
}

type CompatGashaponRecordsResp struct {
	Items []CompatGashaponRecordItem `json:"items"`
	Total int64                      `json:"total"`
}
