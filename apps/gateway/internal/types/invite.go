package types

type InviteInfoResp struct {
	Code          string `json:"code"`
	InvitedCount  int64  `json:"invitedCount"`
	RewardPoints  int64  `json:"rewardPoints"`
	PendingPoints int64  `json:"pendingPoints"`
}

type BindInviteCodeReq struct {
	Code string `json:"code" validate:"required,min=1,max=32"`
}

type BindInviteCodeResp struct {
	Bound        bool `json:"bound"`
	AlreadyBound bool `json:"alreadyBound"`
}

type InviteRecordItem struct {
	InviteeUserId   int64  `json:"inviteeUserId"`
	InviteePublicId string `json:"inviteePublicId"`
	InviteeNickname string `json:"inviteeNickname"`
	RewardPoints    int64  `json:"rewardPoints"`
	Status          int32  `json:"status"`
	BoundAtUnix     int64  `json:"boundAtUnix"`
	RewardAtUnix    int64  `json:"rewardAtUnix"`
	ExpiresAtUnix   int64  `json:"expiresAtUnix"`
}

type InviteRecordListResp struct {
	List []InviteRecordItem `json:"list"`
}
