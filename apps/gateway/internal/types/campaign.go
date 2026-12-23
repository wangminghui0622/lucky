package types

type CampaignPrize struct {
	Kind             int64  `json:"kind"`
	Amount           string `json:"amount"`
	Points           int64  `json:"points"`
	CouponTemplateNo string `json:"couponTemplateNo"`
	CouponName       string `json:"couponName"`
	BoxId            int64  `json:"boxId"`
	BoxName          string `json:"boxName"`
}

type CampaignItem struct {
	CampaignKey    string `json:"campaignKey"`
	Name           string `json:"name"`
	Kind           int64  `json:"kind"`
	StartAt        int64  `json:"startAt"`
	EndAt          int64  `json:"endAt"`
	InWindow       bool   `json:"inWindow"`
	SignedToday    bool   `json:"signedToday"`
	Streak         int64  `json:"streak"`
	TotalDays      int64  `json:"totalDays"`
	SpinsLeft      int64  `json:"spinsLeft"`
	SpinDailyLimit int64  `json:"spinDailyLimit"`
}

type CampaignListResp struct {
	List []CampaignItem `json:"list"`
}

type CampaignWheelSlot struct {
	SlotIndex int64         `json:"slotIndex"`
	Label     string        `json:"label"`
	Weight    int64         `json:"weight"`
	Remaining int64         `json:"remaining"`
	Prize     CampaignPrize `json:"prize"`
}

type CampaignPreviewResp struct {
	CampaignKey         string              `json:"campaignKey"`
	Kind                int64               `json:"kind"`
	AlreadyParticipated bool                `json:"alreadyParticipated"`
	Streak              int64               `json:"streak"`
	NextStreak          int64               `json:"nextStreak"`
	SpinsLeft           int64               `json:"spinsLeft"`
	SpinDailyLimit      int64               `json:"spinDailyLimit"`
	RedemptionTimes     int64               `json:"redemptionTimes"`
	RedemptionUserLimit int64               `json:"redemptionUserLimit"`
	PreviewPrizes       []CampaignPrize     `json:"previewPrizes"`
	Slots               []CampaignWheelSlot `json:"slots"`
}

type CampaignPreviewReq struct {
	CampaignKey string `path:"campaignKey" validate:"required,min=1,max=64"`
	Code        string `form:"code,optional"`
}

type CampaignParticipateReq struct {
	RequestId   string `header:"Idempotency-Key,optional"`
	CampaignKey string `json:"campaignKey" validate:"required,min=1,max=64"`
	Code        string `json:"code,optional"`
}

type CampaignParticipateResp struct {
	RequestId string          `json:"requestId"`
	Replayed  bool            `json:"replayed"`
	Streak    int64           `json:"streak"`
	SpinsLeft int64           `json:"spinsLeft"`
	Prizes    []CampaignPrize `json:"prizes"`
}

type CampaignEntitlementItem struct {
	EntitlementNo string `json:"entitlementNo"`
	BoxId         int64  `json:"boxId"`
	BoxName       string `json:"boxName"`
	Status        int64  `json:"status"`
	GrantedAt     int64  `json:"grantedAt"`
}

type CampaignBoxListResp struct {
	List []CampaignEntitlementItem `json:"list"`
}

type OpenCampaignBoxReq struct {
	EntitlementNo  string `path:"entitlementNo" validate:"required,min=1,max=96"`
	IdempotencyKey string `header:"Idempotency-Key,optional"`
}

type OpenCampaignBoxResp struct {
	RequestId string `json:"requestId"`
	OrderId   string `json:"orderId"`
	OrderNo   string `json:"orderNo"`
	Status    string `json:"status"`
}
