package types

type MatchPrize struct {
	Kind             int32  `json:"kind"`
	Amount           string `json:"amount"`
	Points           int64  `json:"points"`
	CouponTemplateNo string `json:"couponTemplateNo"`
	CouponName       string `json:"couponName"`
	SkuId            int64  `json:"skuId"`
	ItemName         string `json:"itemName"`
	ImageUrl         string `json:"imageUrl,omitempty"`
}

type MatchEntry struct {
	EntryId        int64      `json:"entryId"`
	Name           string     `json:"name"`
	TotalPairCount int32      `json:"totalPairCount"`
	Prize          MatchPrize `json:"prize"`
	Remaining      int64      `json:"remaining"`
	ImageUrl       string     `json:"imageUrl"`
	Weight         int32      `json:"weight"`
}

type MatchFace struct {
	PatternId int32  `json:"patternId"`
	Name      string `json:"name"`
	ImageUrl  string `json:"imageUrl"`
}

type MatchFacePreset struct {
	PresetId int64       `json:"presetId"`
	Name     string      `json:"name"`
	Faces    []MatchFace `json:"faces"`
}

type MatchBackPreset struct {
	PresetId               int64  `json:"presetId"`
	Name                   string `json:"name"`
	BackImageUrl           string `json:"backImageUrl"`
	FaceBackgroundImageUrl string `json:"faceBackgroundImageUrl"`
}

type MatchConfig struct {
	ConfigId                int64             `json:"configId"`
	Name                    string            `json:"name"`
	RoundsPerPurchase       int32             `json:"roundsPerPurchase"`
	MaxPairCount            int32             `json:"maxPairCount"`
	PurchasePrice           string            `json:"purchasePrice"`
	WalletKind              int32             `json:"walletKind"`
	SecondDestinyEnabled    bool              `json:"secondDestinyEnabled"`
	DeckStrategy            int32             `json:"deckStrategy"`
	PatternWeights          []int32           `json:"patternWeights"`
	ExactMinPairCount       int32             `json:"exactMinPairCount"`
	ExactMaxPairCount       int32             `json:"exactMaxPairCount"`
	ExactAttemptLimit       int32             `json:"exactAttemptLimit"`
	FacePresets             []MatchFacePreset `json:"facePresets"`
	BackPresets             []MatchBackPreset `json:"backPresets"`
	DefaultFacePresetId     int64             `json:"defaultFacePresetId"`
	DefaultBackPresetId     int64             `json:"defaultBackPresetId"`
	KingPrizeTotalPairCount int32             `json:"kingPrizeTotalPairCount"`
	KingRewardPoints        string            `json:"kingRewardPoints"`
	Status                  int32             `json:"status"`
	Entries                 []MatchEntry      `json:"entries"`
	InitialHandSize         int32             `json:"initialHandSize"`
	PairSize                int32             `json:"pairSize"`
	ReplenishCount          int32             `json:"replenishCount"`
	DestinyDoubleEnabled    bool              `json:"destinyDoubleEnabled"`
	DestinyIncome           int64             `json:"destinyIncome"`
	DoubleDestinyBuff       int32             `json:"doubleDestinyBuff"`
	DestinyReplenishCost    int32             `json:"destinyReplenishCost"`
	ResumeEnabled           bool              `json:"resumeEnabled"`
	HostModeEnabled         bool              `json:"hostModeEnabled"`
	BuffChanceBps           int64             `json:"buffChanceBps"`
}

type MatchKingStatus struct {
	Exists        bool   `json:"exists"`
	UserId        int64  `json:"userId"`
	UserNickname  string `json:"userNickname"`
	AvatarUrl     string `json:"avatarUrl"`
	StartDraw     int64  `json:"startDraw"`
	TotalDraws    int64  `json:"totalDraws"`
	DrawCount     int64  `json:"drawCount"`
	PendingReward string `json:"pendingReward"`
	RewardPerDraw string `json:"rewardPerDraw"`
	StartedAt     int64  `json:"startedAt"`
}

type MatchKingReign struct {
	UserId         int64  `json:"userId"`
	UserNickname   string `json:"userNickname"`
	AvatarUrl      string `json:"avatarUrl"`
	StartDraw      int64  `json:"startDraw"`
	EndDraw        int64  `json:"endDraw"`
	DrawCount      int64  `json:"drawCount"`
	RewardPoints   string `json:"rewardPoints"`
	CreditedPoints int64  `json:"creditedPoints"`
	StartedAt      int64  `json:"startedAt"`
	EndedAt        int64  `json:"endedAt"`
	Active         bool   `json:"active"`
}

type MatchKingHistoryResp struct {
	List          []MatchKingReign `json:"list"`
	NextPageToken string           `json:"nextPageToken"`
	Total         int64            `json:"total"`
}

type MatchAppearance struct {
	FacePresetId       int64   `json:"facePresetId"`
	BackPresetId       int64   `json:"backPresetId"`
	OwnedFacePresetIds []int64 `json:"ownedFacePresetIds"`
}

type MatchConfigResp struct {
	Config     MatchConfig     `json:"config"`
	King       MatchKingStatus `json:"king"`
	Appearance MatchAppearance `json:"appearance"`
}

type MatchPoolReq struct {
	ConfigId int64 `path:"configId" validate:"gte=1"`
}

type MatchKingHistoryReq struct {
	ConfigId int64 `path:"configId" validate:"gte=1"`
	Page     int32 `form:"page,optional"`
	PageSize int32 `form:"pageSize,optional"`
}

type MatchSessionReq struct {
	SessionId int64 `path:"sessionId" validate:"gte=1"`
}

type MatchRoundReq struct {
	SessionId int64 `path:"sessionId" validate:"gte=1"`
	RoundNo   int32 `path:"roundNo" validate:"gte=1"`
}

type MatchConfigSummary struct {
	ConfigId          int64  `json:"configId"`
	Name              string `json:"name"`
	PurchasePrice     string `json:"purchasePrice"`
	RoundsPerPurchase int32  `json:"roundsPerPurchase"`
	MaxPairCount      int32  `json:"maxPairCount"`
	Status            int32  `json:"status"`
	CoverImage        string `json:"coverImage"`
}

type MatchConfigListResp struct {
	Configs []MatchConfigSummary `json:"configs"`
}

type MatchPurchaseReq struct {
	RequestId        string                     `header:"Idempotency-Key,optional"`
	ConfigId         int64                      `json:"configId" validate:"required,gte=1"`
	FacePresetId     int64                      `json:"facePresetId,optional"`
	BackPresetId     int64                      `json:"backPresetId,optional"`
	PaymentMethod    string                     `json:"paymentMethod,optional" validate:"omitempty,oneof=WALLET ALIPAY WECHAT BANK_CARD"`
	UserCouponId     int64                      `json:"userCouponId,optional"`
	UseLoyaltyOffset bool                       `json:"useLoyaltyOffset,optional"`
	EligibilityFacts map[string]EligibilityFact `json:"eligibilityFacts,optional"`
}

type MatchPurchaseResp struct {
	RequestId          string `json:"requestId,omitempty"`
	SessionId          int64  `json:"sessionId"`
	PurchasedRounds    int32  `json:"purchasedRounds"`
	PaidMinor          int64  `json:"paidMinor"`
	GrossFen           int64  `json:"grossFen"`
	CouponDiscountFen  int64  `json:"couponDiscountFen"`
	CouponNo           string `json:"couponNo"`
	LoyaltyPointsDebit int64  `json:"loyaltyPointsDebit"`
	LoyaltyFen         int64  `json:"loyaltyFen"`
	PayableFen         int64  `json:"payableFen"`
	CashFen            int64  `json:"cashFen"`
	State              int32  `json:"state"`
	FacePresetId       int64  `json:"facePresetId"`
	BackPresetId       int64  `json:"backPresetId"`
	// 外部支付字段：pending 时 sessionId=0，前端轮询 paymentStatus。
	Status        string `json:"status"`
	PaymentId     string `json:"paymentId,omitempty"`
	PaymentMethod string `json:"paymentMethod,omitempty"`
	PayUrl        string `json:"payUrl,omitempty"`
	PayParams     string `json:"payParams,omitempty"`
	ExpireAt      int64  `json:"expireAt,omitempty"`
}

type MatchPaymentStatusReq struct {
	RequestId string `path:"requestId"`
}

type MatchQuoteReq struct {
	RequestId        string `header:"Idempotency-Key,optional"`
	ConfigId         int64  `json:"configId" validate:"required,gte=1"`
	UserCouponId     int64  `json:"userCouponId,optional"`
	UseLoyaltyOffset bool   `json:"useLoyaltyOffset,optional"`
}

type MatchQuoteResp struct {
	RequestId           string `json:"requestId"`
	QuoteToken          string `json:"quoteToken"`
	GrossFen            int64  `json:"grossFen"`
	CouponDiscountFen   int64  `json:"couponDiscountFen"`
	CouponNo            string `json:"couponNo"`
	LoyaltyPointsDebit  int64  `json:"loyaltyPointsDebit"`
	LoyaltyFen          int64  `json:"loyaltyFen"`
	PayableFen          int64  `json:"payableFen"`
	CashFen             int64  `json:"cashFen"`
	LoyaltyPointBalance int64  `json:"loyaltyPointBalance"`
	LoyaltyOffsetRate   int64  `json:"loyaltyOffsetRate"`
	LoyaltyMaxFen       int64  `json:"loyaltyMaxFen"`
}

type MatchRoundBrief struct {
	RoundNo   int32 `json:"roundNo"`
	State     int32 `json:"state"`
	PairCount int32 `json:"pairCount"`
}

type MatchSettlement struct {
	TotalPairCount int32      `json:"totalPairCount"`
	FinalHash      string     `json:"finalHash"`
	Prize          MatchPrize `json:"prize"`
	Status         int32      `json:"status"`
}

type MatchSessionResp struct {
	SessionId              int64             `json:"sessionId"`
	ConfigId               int64             `json:"configId"`
	State                  int32             `json:"state"`
	PurchasedRounds        int32             `json:"purchasedRounds"`
	CompletedRounds        int32             `json:"completedRounds"`
	CurrentRound           int32             `json:"currentRound"`
	DestinyPatternId       int32             `json:"destinyPatternId"`
	SecondDestinyEnabled   bool              `json:"secondDestinyEnabled"`
	SecondDestinyPatternId int32             `json:"secondDestinyPatternId"`
	Rounds                 []MatchRoundBrief `json:"rounds"`
	Settlement             *MatchSettlement  `json:"settlement,omitempty"`
	FacePresetId           int64             `json:"facePresetId"`
	BackPresetId           int64             `json:"backPresetId"`
	BuffOffered            bool              `json:"buffOffered"`
	BuffActive             bool              `json:"buffActive"`
	BuffChoice             int32             `json:"buffChoice"`
}

type MatchRoundResp struct {
	RoundNo                int32    `json:"roundNo"`
	State                  int32    `json:"state"`
	HandCardIds            []int32  `json:"handCardIds"`
	DrawPosition           int32    `json:"drawPosition"`
	PairCount              int32    `json:"pairCount"`
	MaxPairCount           int32    `json:"maxPairCount"`
	AvailableDestiny       int32    `json:"availableDestiny"`
	DestinyDraws           int32    `json:"destinyDraws"`
	DestinyPairBonusGains  int32    `json:"destinyPairBonusGains"`
	SeedCommitment         string   `json:"seedCommitment"`
	Actions                []string `json:"actions"`
	Terminal               bool     `json:"terminal"`
	ResultHash             string   `json:"resultHash"`
	DestinyPatternId       int32    `json:"destinyPatternId"`
	SecondDestinyPatternId int32    `json:"secondDestinyPatternId"`
	PairSize               int32    `json:"pairSize"`
}

type MatchDestinyReq struct {
	PatternId  int32 `json:"patternId" validate:"required,gte=1,lte=9"`
	BuffChoice int32 `json:"buffChoice,optional" validate:"omitempty,gte=0,lte=9"`
}

type MatchActionResp struct {
	PatternId  int32  `json:"patternId"`
	Status     string `json:"status"`
	BuffActive bool   `json:"buffActive"`
}

type MatchPairReq struct {
	Cards      []int32 `json:"cards,optional"`
	FirstCard  int32   `json:"firstCard,optional"`
	SecondCard int32   `json:"secondCard,optional"`
}

type MatchRoundActionResp struct {
	Round MatchRoundResp `json:"round"`
}

type MatchCompleteResp struct {
	Round        MatchRoundResp   `json:"round"`
	SessionState int32            `json:"sessionState"`
	Settlement   *MatchSettlement `json:"settlement,omitempty"`
}

type MatchSkipResp struct {
	SessionId    int64            `json:"sessionId"`
	SessionState int32            `json:"sessionState"`
	Settlement   *MatchSettlement `json:"settlement,omitempty"`
}

type MatchSetAppearanceReq struct {
	ConfigId     int64 `json:"configId" validate:"required,gte=1"`
	FacePresetId int64 `json:"facePresetId,optional"`
	BackPresetId int64 `json:"backPresetId,optional"`
}

type MatchRecordListReq struct {
	Page     int32 `form:"page,optional"`
	PageSize int32 `form:"pageSize,optional"`
}

type MatchAwardItem struct {
	PrizeIndex       int32  `json:"prizeIndex"`
	Unit             int32  `json:"unit"`
	Name             string `json:"name"`
	Grade            string `json:"grade"`
	PrizeKind        int32  `json:"prizeKind"`
	CashFen          int64  `json:"cashFen"`
	PointsAmount     int64  `json:"pointsAmount"`
	CouponTemplateNo string `json:"couponTemplateNo"`
	SkuId            int64  `json:"skuId"`
	ImageUrl         string `json:"imageUrl"`
}

type MatchRecordItem struct {
	RecordId       int64            `json:"recordId"`
	RequestId      string           `json:"requestId"`
	PoolId         int64            `json:"poolId"`
	PoolName       string           `json:"poolName"`
	Count          int32            `json:"count"`
	TotalPairCount int32            `json:"totalPairCount"`
	Status         string           `json:"status"`
	AmountFen      int64            `json:"amountFen"`
	PaymentMethod  string           `json:"paymentMethod,omitempty"`
	CreatedAt      int64            `json:"createdAt"`
	Awards         []MatchAwardItem `json:"awards"`
}

type MatchRecordListResp struct {
	List  []MatchRecordItem `json:"list"`
	Total int64             `json:"total"`
}

type MatchFaceGalleryItem struct {
	Id       int64  `json:"id"`
	ImageUrl string `json:"imageUrl"`
}

type MatchFaceGalleryResp struct {
	Items []MatchFaceGalleryItem `json:"items"`
	Total int64                  `json:"total"`
}

type MatchFaceGroupFace struct {
	PatternId int32  `json:"patternId"`
	Name      string `json:"name"`
	ImageUrl  string `json:"imageUrl"`
}

type MatchFaceGroup struct {
	Id            int64                `json:"id"`
	Name          string               `json:"name"`
	CoverImageUrl string               `json:"coverImageUrl"`
	Faces         []MatchFaceGroupFace `json:"faces"`
	SystemFaceId  int64                `json:"systemFaceId,omitempty"`
	IsSystem      bool                 `json:"isSystem"`
	IsSystemInuse bool                 `json:"isSystemInuse"`
	IsSelfInuse   bool                 `json:"isSelfInuse"`
}

type MatchFaceGroupsResp struct {
	Items []MatchFaceGroup `json:"items"`
	Total int64            `json:"total"`
}

type MatchFaceGroupQueryReq struct {
	Id int64 `form:"id,optional"`
}

type MatchCreateFacePresetReq struct {
	Name      string   `json:"name"`
	ImageUrls []string `json:"imageUrls"`
}

type MatchPresetIdReq struct {
	Id int64 `path:"id" validate:"gte=1"`
}

type MatchUpdatedResp struct {
	Updated bool `json:"updated"`
}

type MatchDeletedResp struct {
	Deleted bool `json:"deleted"`
}

type MatchBackPresetItem struct {
	Id           int64  `json:"id"`
	Name         string `json:"name"`
	ImageUrl     string `json:"imageUrl"`
	BackImageUrl string `json:"backImageUrl"`
	IsDefault    bool   `json:"isDefault"`
	IsInuse      bool   `json:"isInuse"`
}

type MatchBackPresetsResp struct {
	Items []MatchBackPresetItem `json:"items"`
	Total int64                 `json:"total"`
}
