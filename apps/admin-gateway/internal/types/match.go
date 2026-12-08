package types

type AdminMatchPrize struct {
	PrizeIndex       int32  `json:"prizeIndex"`
	TotalPairCount   int32  `json:"totalPairCount"`
	Quantity         int32  `json:"quantity" validate:"gte=1"`
	Remaining        int32  `json:"remaining" validate:"gte=0"`
	Name             string `json:"name"`
	Grade            string `json:"grade"`
	PrizeKind        int32  `json:"prizeKind"`
	CashFen          int64  `json:"cashFen"`
	PointsAmount     int64  `json:"pointsAmount"`
	CouponTemplateNo string `json:"couponTemplateNo"`
	SkuId            int64  `json:"skuId"`
	ImageUrl         string `json:"imageUrl"`
}

type AdminMatchPool struct {
	PoolId            int64             `json:"poolId"`
	Name              string            `json:"name"`
	Status            int32             `json:"status"`
	PriceFen          int64             `json:"priceFen"`
	RoundsPerPurchase int32             `json:"roundsPerPurchase"`
	MaxPairCount      int32             `json:"maxPairCount"`
	ConfigJson        string            `json:"configJson"`
	Version           int32             `json:"version"`
	PublishedAt       int64             `json:"publishedAt"`
	CreatedAt         int64             `json:"createdAt"`
	UpdatedAt         int64             `json:"updatedAt"`
	Prizes            []AdminMatchPrize `json:"prizes"`
}

type ListAdminMatchPoolsReq struct {
	Page      int32  `form:"page,optional"`
	PageSize  int32  `form:"pageSize,optional"`
	PageToken string `form:"pageToken,optional"`
	Status    int32  `form:"status,optional"`
}

type ListAdminMatchPoolsResp struct {
	Items         []AdminMatchPool `json:"items"`
	NextPageToken string           `json:"nextPageToken"`
}

type MatchPoolIdReq struct {
	PoolId int64 `path:"poolId" validate:"gte=1"`
}

type CreateMatchPoolReq struct {
	RequestId         string            `header:"Idempotency-Key,optional"`
	Name              string            `json:"name" validate:"required,min=1,max=64"`
	PriceFen          int64             `json:"priceFen" validate:"required,gt=0"`
	RoundsPerPurchase int32             `json:"roundsPerPurchase" validate:"required,gte=1,lte=100"`
	MaxPairCount      int32             `json:"maxPairCount" validate:"required,gte=1,lte=27"`
	ConfigJson        string            `json:"configJson,optional"`
	Prizes            []AdminMatchPrize `json:"prizes" validate:"required,min=1"`
}

type UpdateMatchPoolReq struct {
	PoolId            int64             `path:"poolId" validate:"gte=1"`
	RequestId         string            `header:"Idempotency-Key,optional"`
	Name              string            `json:"name" validate:"required,min=1,max=64"`
	PriceFen          int64             `json:"priceFen" validate:"required,gt=0"`
	RoundsPerPurchase int32             `json:"roundsPerPurchase,optional" validate:"omitempty,gte=1,lte=100"`
	MaxPairCount      int32             `json:"maxPairCount,optional" validate:"omitempty,gte=1,lte=27"`
	ConfigJson        string            `json:"configJson,optional"`
	Prizes            []AdminMatchPrize `json:"prizes,optional" validate:"omitempty,min=1"`
}
