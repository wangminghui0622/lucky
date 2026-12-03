package types

// ── 对对碰管理后台：全局规则 ──
type MemoryMatchGlobalRules struct {
	Id                   int64  `json:"id,optional"`
	Name                 string `json:"name,optional"`
	PairProbabilityMode  int64  `json:"pairProbabilityMode,optional"`
	InitialHandCount     int64  `json:"initialHandCount,optional"`
	PairSize             int64  `json:"pairSize,optional"`
	ReplenishCount       int64  `json:"replenishCount,optional"`
	SecondDestinyEnabled int64  `json:"secondDestinyEnabled,optional"`
	DestinyDoubleEnabled int64  `json:"destinyDoubleEnabled,optional"`
	DestinyIncome        int64  `json:"destinyIncome,optional"`
	DoubleDestinyBuff    int64  `json:"doubleDestinyBuff,optional"`
	DestinyReplenishCost int64  `json:"destinyReplenishCost,optional"`
	ResumeEnabled        int64  `json:"resumeEnabled,optional"`
	HostModeEnabled      int64  `json:"hostModeEnabled,optional"`
	HostMinPairs         int64  `json:"hostMinPairs,optional"`
	HostShareBps         int64  `json:"hostShareBps,optional"`
	RevenueBase          int64  `json:"revenueBase,optional"`
	LedgerType           int64  `json:"ledgerType,optional"`
	Status               int64  `json:"status,optional"`
	CreatedAt            string `json:"createdAt,optional"`
	UpdatedAt            string `json:"updatedAt,optional"`
}

type GetMemoryMatchGlobalRulesResp struct {
	Rules MemoryMatchGlobalRules `json:"rules"`
}

type SaveMemoryMatchGlobalRulesReq struct {
	Rules MemoryMatchGlobalRules `json:"rules"`
}

type SaveMemoryMatchGlobalRulesResp struct {
	Rules MemoryMatchGlobalRules `json:"rules"`
}

// ── 对对碰管理后台：牌堆模板 ──
type MemoryMatchDeckTemplate struct {
	Id         int64  `json:"id,optional"`
	Name       string `json:"name,optional"`
	Status     int64  `json:"status,optional"`
	TotalCards int64  `json:"totalCards,optional"`
	Weight     int64  `json:"weight,optional"`
	ConfigJson string `json:"configJson,optional"`
	CreatedAt  string `json:"createdAt,optional"`
	UpdatedAt  string `json:"updatedAt,optional"`
}

type ListMemoryMatchDeckTemplatesReq struct {
	Keyword  string `form:"keyword,optional"`
	Status   int64  `form:"status,optional"`
	Page     int64  `form:"page,optional"`
	PageSize int64  `form:"pageSize,optional"`
}

type ListMemoryMatchDeckTemplatesResp struct {
	Items []MemoryMatchDeckTemplate `json:"items"`
	Total int64                     `json:"total"`
}

type SaveMemoryMatchDeckTemplateReq struct {
	Template MemoryMatchDeckTemplate `json:"template"`
}

type SaveMemoryMatchDeckTemplateResp struct {
	Template MemoryMatchDeckTemplate `json:"template"`
}

type MemoryMatchIdReq struct {
	Id int64 `path:"id" validate:"gte=1"`
}

type DeleteMemoryMatchDeckTemplateResp struct {
	Deleted bool `json:"deleted"`
}

// ── 对对碰管理后台：外观池 ──
type MemoryMatchAppearanceItem struct {
	Id             int64  `json:"id,optional"`
	Type           int64  `json:"type,optional"`
	Name           string `json:"name,optional"`
	ImageUrl       string `json:"imageUrl,optional"`
	BackImageUrl   string `json:"backImageUrl,optional"`
	Status         int64  `json:"status,optional"`
	Free           int64  `json:"free,optional"`
	ExchangePoints string `json:"exchangePoints,optional"`
	FunctionType   string `json:"functionType,optional"`
	FunctionConfig string `json:"functionConfig,optional"`
	Weight         int64  `json:"weight,optional"`
	CreatedAt      string `json:"createdAt,optional"`
	UpdatedAt      string `json:"updatedAt,optional"`
}

type ListMemoryMatchAppearancesReq struct {
	Type     int64  `form:"type,optional"`
	Status   int64  `form:"status,optional"`
	Keyword  string `form:"keyword,optional"`
	Page     int64  `form:"page,optional"`
	PageSize int64  `form:"pageSize,optional"`
}

type ListMemoryMatchAppearancesResp struct {
	Items []MemoryMatchAppearanceItem `json:"items"`
	Total int64                       `json:"total"`
}

type SaveMemoryMatchAppearanceReq struct {
	Item MemoryMatchAppearanceItem `json:"item"`
}

type SaveMemoryMatchAppearanceResp struct {
	Item MemoryMatchAppearanceItem `json:"item"`
}

type DeleteMemoryMatchAppearanceResp struct {
	Deleted bool `json:"deleted"`
}
