package types

type CouponItem struct {
	Id         int64  `json:"id"`
	CouponNo   string `json:"couponNo"`
	TemplateNo string `json:"templateNo"`
	Name       string `json:"name"`
	Kind       int64  `json:"kind"`
	Value      int64  `json:"value"`
	MinGross   int64  `json:"minGross"`
	Status     int64  `json:"status"`
	ExpiresAt  string `json:"expiresAt"`
	Usable     bool   `json:"usable"`
}

type CouponListResp struct {
	List []CouponItem `json:"list"`
}

type CouponTemplateItem struct {
	Id         int64  `json:"id"`
	TemplateNo string `json:"templateNo"`
	Name       string `json:"name"`
	Kind       int64  `json:"kind"`
	Value      int64  `json:"value"`
	MinGross   int64  `json:"minGross"`
	Claimed    bool   `json:"claimed"`
}

type CouponTemplateListResp struct {
	List []CouponTemplateItem `json:"list"`
}

type ClaimCouponReq struct {
	TemplateNo string `json:"templateNo" validate:"required,min=1,max=64"`
}

type ClaimCouponResp struct {
	CouponNo string `json:"couponNo"`
}
