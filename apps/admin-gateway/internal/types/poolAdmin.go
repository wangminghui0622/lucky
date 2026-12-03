package types

type VoidAdminPoolItem struct {
	PoolId int64  `json:"poolId"`
	Mode   string `json:"mode"`
}

type VoidAdminPoolsReq struct {
	Pools []VoidAdminPoolItem `json:"pools"`
}

type VoidAdminPoolsResp struct {
	Voided int64 `json:"voided"`
}

type PoolHistoryItem struct {
	Id         int64  `json:"id"`
	Mode       string `json:"mode"`
	Action     string `json:"action"`
	BeforeJson string `json:"beforeJson"`
	AfterJson  string `json:"afterJson"`
	Reason     string `json:"reason"`
	OperatorId int64  `json:"operatorId"`
	CreatedAt  int64  `json:"createdAt"`
}

type ListPoolHistoryResp struct {
	Items []PoolHistoryItem `json:"items"`
}
