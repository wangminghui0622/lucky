package store

import (
	"errors"
	"time"
)

var (
	ErrNotFound        = errors.New("not found")
	ErrSoldOut         = errors.New("sold out")
	ErrConflict        = errors.New("conflict")
	ErrForbidden       = errors.New("forbidden")
	ErrInvalid         = errors.New("invalid argument")
	ErrPrizeExhausted  = errors.New("prize pool exhausted")
	ErrDuplicate       = errors.New("duplicate request")
	ErrUnauthenticated = errors.New("unauthenticated")
)

type Pool struct {
	ID               int64      `json:"id"`
	Name             string     `json:"name"`
	Status           int32      `json:"status"`
	TotalTickets     int64      `json:"totalTickets"`
	PriceFen         int64      `json:"priceFen"`
	BucketCount      int32      `json:"bucketCount"`
	TicketNext       int64      `json:"ticketNext"`
	ConfigJSON       string     `json:"configJson"`
	Version          int32      `json:"version"`
	PublishedAt      *time.Time `json:"publishedAt"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	RemainingTickets int64      `json:"remainingTickets" gorm:"-"`
	Prizes           []Prize    `json:"prizes" gorm:"-"`
}

type Prize struct {
	ID               int64  `json:"id"`
	PoolID           int64  `json:"poolId"`
	PrizeIndex       int32  `json:"prizeIndex"`
	Name             string `json:"name"`
	Grade            string `json:"grade"`
	Weight           int32  `json:"weight"`
	Quantity         int32  `json:"quantity"`
	Remaining        int32  `json:"remaining"`
	AvailableCount   int32  `json:"availableCount" gorm:"column:available_count"`
	Available        bool   `json:"available" gorm:"column:available"`
	IsPrize          bool   `json:"isPrize"`
	PrizeKind        int32  `json:"prizeKind"`
	CashFen          int64  `json:"cashFen"`
	PointsAmount     int64  `json:"pointsAmount"`
	CouponTemplateNo string `json:"couponTemplateNo"`
	SkuID            int64  `json:"skuId"`
	ImageURL         string `json:"imageUrl"`
	SpecialKind      int32  `json:"specialKind"`
	StageOrder       int32  `json:"stageOrder"`
	TargetValue      string `json:"targetValue"`
}

type Order struct {
	ID               int64      `json:"id"`
	RequestID        string     `json:"requestId"`
	RequestHash      string     `json:"requestHash"`
	PoolID           int64      `json:"poolId"`
	UserID           int64      `json:"userId"`
	Count            int32      `json:"count"`
	AmountFen        int64      `json:"amountFen"`
	PaymentMethod    int32      `json:"paymentMethod"`
	Status           int32      `json:"status"`
	TicketStart      int64      `json:"ticketStart"`
	TicketEnd        int64      `json:"ticketEnd"`
	BucketNo         int32      `json:"bucketNo"`
	PaymentID        string     `json:"paymentId"`
	EngineSeed       string     `json:"engineSeed"`
	ExpireAt         *time.Time `json:"expireAt"`
	CreatedAt        time.Time  `json:"createdAt"`
	UpdatedAt        time.Time  `json:"updatedAt"`
	RemainingTickets int64      `json:"remainingTickets" gorm:"-"`
	Awards           []Award    `json:"awards" gorm:"-"`
}

type Award struct {
	ID               int64     `json:"id"`
	RequestID        string    `json:"requestId"`
	PoolID           int64     `json:"poolId"`
	UserID           int64     `json:"userId"`
	PrizeIndex       int32     `json:"prizeIndex"`
	Unit             int32     `json:"unit"`
	Name             string    `json:"name"`
	Grade            string    `json:"grade"`
	SpecialKind      int32     `json:"specialKind"`
	PrizeKind        int32     `json:"prizeKind"`
	CashFen          int64     `json:"cashFen"`
	PointsAmount     int64     `json:"pointsAmount"`
	CouponTemplateNo string    `json:"couponTemplateNo"`
	SkuID            int64     `json:"skuId"`
	ImageURL         string    `json:"imageUrl"`
	GrantStatus      int32     `json:"grantStatus"`
	CreatedAt        time.Time `json:"createdAt"`
}

type ReserveInput struct {
	RequestID     string
	PoolID        int64
	UserID        int64
	Count         int32
	PaymentMethod int32
	EngineSeed    string
	ExpireAt      time.Time
}

type DrawInput struct {
	RequestID string
	UserID    int64
	PaymentID string
}

type PrizeInput struct {
	PrizeIndex       int32
	Name             string
	Grade            string
	Weight           int32
	Quantity         int32
	IsPrize          bool
	PrizeKind        int32
	CashFen          int64
	PointsAmount     int64
	CouponTemplateNo string
	SkuID            int64
	ImageURL         string
	SpecialKind      int32
	StageOrder       int32
	TargetValue      string
}

type CreatePoolInput struct {
	Name         string
	TotalTickets int64
	PriceFen     int64
	BucketCount  int32
	ConfigJSON   string
	Prizes       []PrizeInput
}

type UpdatePoolInput struct {
	ID           int64
	Name         string
	TotalTickets int64
	PriceFen     int64
	BucketCount  int32
	ConfigJSON   string
	Prizes       []PrizeInput
}
