package types

type AdminProductListReq struct {
	Page          int    `form:"page,default=1"`
	PageSize      int    `form:"pageSize,default=15"`
	Keyword       string `form:"keyword,optional"`
	BrandId       uint64 `form:"brandId,optional"`
	SeriesId      uint64 `form:"seriesId,optional"`
	IpId          uint64 `form:"ipId,optional"`
	SaleType      string `form:"saleType,optional"`
	MinPriceMinor int64  `form:"minPriceMinor,optional"`
	MaxPriceMinor int64  `form:"maxPriceMinor,optional"`
	SortBy        string `form:"sortBy,optional"`
	SortOrder     string `form:"sortOrder,optional"`
	Status        string `form:"status,optional"`
}

type AdminProductItem struct {
	ProductId       uint64 `json:"productId,string"`
	ProductCode     string `json:"productCode"`
	Title           string `json:"title"`
	Status          int32  `json:"status"`
	Version         uint64 `json:"version"`
	IpId            uint64 `json:"ipId"`
	IpName          string `json:"ipName"`
	BrandId         uint64 `json:"brandId"`
	BrandName       string `json:"brandName"`
	SeriesId        uint64 `json:"seriesId"`
	SeriesName      string `json:"seriesName"`
	SaleType        string `json:"saleType"`
	ShippedQuantity uint64 `json:"shippedQuantity"`
	CostAmountMinor int64  `json:"costAmountMinor"`
	CoverUrl        string `json:"coverUrl"`
	SaleAmountMinor int64  `json:"saleAmountMinor"`
}

type AdminProductListResp struct {
	Products []AdminProductItem `json:"products"`
	Total    uint64             `json:"total"`
	Page     uint32             `json:"page"`
	PageSize uint32             `json:"pageSize"`
}

type AdminProductDetailParam struct {
	Name  string `json:"name"`
	Value string `json:"value"`
}

type AdminProductDetail struct {
	Product       AdminProductItem          `json:"product"`
	TotalStock    uint64                    `json:"totalStock"`
	FrozenStock   uint64                    `json:"frozenStock"`
	HalfBodyImage string                    `json:"halfBodyImage"`
	ThumbUrl      string                    `json:"thumbUrl"`
	DetailIntro   string                    `json:"detailIntro"`
	DetailImages  []string                  `json:"detailImages"`
	DetailParams  []AdminProductDetailParam `json:"detailParams"`
}

type CreateAdminProductReq struct {
	ProductCode     string                    `json:"productCode,optional"`
	Title           string                    `json:"title"`
	IpId            uint64                    `json:"ipId"`
	BrandId         uint64                    `json:"brandId"`
	SeriesId        uint64                    `json:"seriesId"`
	SaleType        string                    `json:"saleType,optional"`
	CostAmountMinor int64                     `json:"costAmountMinor,optional"`
	SaleAmountMinor int64                     `json:"saleAmountMinor,optional"`
	CoverUrl        string                    `json:"coverUrl,optional"`
	TotalStock      uint64                    `json:"totalStock,optional"`
	FrozenStock     uint64                    `json:"frozenStock,optional"`
	HalfBodyImage   string                    `json:"halfBodyImage,optional"`
	ThumbUrl        string                    `json:"thumbUrl,optional"`
	DetailIntro     string                    `json:"detailIntro,optional"`
	DetailImages    []string                  `json:"detailImages,optional"`
	DetailParams    []AdminProductDetailParam `json:"detailParams,optional"`
}

type UpdateAdminProductReq struct {
	ProductId       uint64                    `path:"productId"`
	Title           string                    `json:"title"`
	IpId            uint64                    `json:"ipId"`
	BrandId         uint64                    `json:"brandId"`
	SeriesId        uint64                    `json:"seriesId"`
	SaleType        string                    `json:"saleType,optional"`
	CostAmountMinor int64                     `json:"costAmountMinor,optional"`
	SaleAmountMinor int64                     `json:"saleAmountMinor,optional"`
	CoverUrl        string                    `json:"coverUrl,optional"`
	TotalStock      uint64                    `json:"totalStock,optional"`
	FrozenStock     uint64                    `json:"frozenStock,optional"`
	HalfBodyImage   string                    `json:"halfBodyImage,optional"`
	ThumbUrl        string                    `json:"thumbUrl,optional"`
	DetailIntro     string                    `json:"detailIntro,optional"`
	DetailImages    []string                  `json:"detailImages,optional"`
	DetailParams    []AdminProductDetailParam `json:"detailParams,optional"`
}

type CopyAdminProductReq struct {
	ProductId uint64 `path:"productId"`
}
