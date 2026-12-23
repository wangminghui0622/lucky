package types

type UpdateProfileReq struct {
	Nickname string `json:"nickname,optional" validate:"omitempty,max=32"`
}

type RefreshTokenReq struct {
	Token             string `json:"token,optional"`
	RefreshToken      string `json:"refreshToken,optional"`
	ClientFingerprint string `json:"clientFingerprint,optional"`
	TenantId          int64  `json:"tenantId,optional"`
	Authorization     string `header:"Authorization,optional"`
}

type RefreshTokenResp struct {
	Token            string `json:"token"`
	RefreshToken     string `json:"refreshToken,omitempty"`
	AccessExpiresAt  int64  `json:"accessExpiresAt,omitempty"`
	RefreshExpiresAt int64  `json:"refreshExpiresAt,omitempty"`
	SessionId        string `json:"sessionId,omitempty"`
}

type HomeBannerItem struct {
	Id           uint64 `json:"id"`
	Position     int32  `json:"position"`
	Type         string `json:"type"`
	Name         string `json:"name"`
	ImageUrl     string `json:"imageUrl"`
	TargetPoolId int64  `json:"targetPoolId"`
}

type HomeBannersResp struct {
	Items []HomeBannerItem `json:"items"`
	Total uint64           `json:"total"`
}

type HomeQuickEntry struct {
	Id         uint64 `json:"id"`
	Key        string `json:"key"`
	Name       string `json:"name"`
	Icon       string `json:"icon"`
	IconUrl    string `json:"iconUrl"`
	Background string `json:"background"`
	Action     string `json:"action"`
	Path       string `json:"path"`
	Sort       int32  `json:"sort"`
}

type HomeEntriesResp struct {
	Items []HomeQuickEntry `json:"items"`
	Total uint64           `json:"total"`
}
