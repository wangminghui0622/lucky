package types

type CatalogListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=15"`
	Keyword  string `form:"keyword,optional"`
	BrandId  uint64 `form:"brandId,optional"`
}

type CatalogIp struct {
	IpId       uint64 `json:"ipId"`
	Name       string `json:"name"`
	SortWeight int32  `json:"sortWeight"`
}

type CatalogIpListResp struct {
	Ips      []CatalogIp `json:"ips"`
	Total    uint64      `json:"total"`
	Page     uint32      `json:"page"`
	PageSize uint32      `json:"pageSize"`
}

type CreateCatalogIpReq struct {
	Name       string `json:"name" validate:"required,max=128"`
	SortWeight int32  `json:"sortWeight" validate:"gte=0"`
}

type UpdateCatalogIpReq struct {
	IpId       uint64 `path:"ipId" validate:"gte=1"`
	Name       string `json:"name" validate:"required,max=128"`
	SortWeight int32  `json:"sortWeight" validate:"gte=0"`
}

type CatalogBrand struct {
	BrandId uint64 `json:"brandId"`
	Name    string `json:"name"`
	Logo    string `json:"logo"`
}

type CatalogBrandListResp struct {
	Brands   []CatalogBrand `json:"brands"`
	Total    uint64         `json:"total"`
	Page     uint32         `json:"page"`
	PageSize uint32         `json:"pageSize"`
}

type CreateCatalogBrandReq struct {
	Name string `json:"name" validate:"required,max=128"`
	Logo string `json:"logo,optional" validate:"max=512"`
}

type UpdateCatalogBrandReq struct {
	BrandId uint64 `path:"brandId" validate:"gte=1"`
	Name    string `json:"name" validate:"required,max=128"`
	Logo    string `json:"logo,optional" validate:"max=512"`
}

type CatalogSeries struct {
	SeriesId   uint64 `json:"seriesId"`
	Name       string `json:"name"`
	BrandId    uint64 `json:"brandId"`
	BrandName  string `json:"brandName"`
	SortWeight int32  `json:"sortWeight"`
}

type CatalogSeriesListResp struct {
	Series   []CatalogSeries `json:"series"`
	Total    uint64          `json:"total"`
	Page     uint32          `json:"page"`
	PageSize uint32          `json:"pageSize"`
}

type CreateCatalogSeriesReq struct {
	Name       string `json:"name" validate:"required,max=128"`
	BrandId    uint64 `json:"brandId" validate:"gte=1"`
	SortWeight int32  `json:"sortWeight" validate:"gte=0"`
}

type UpdateCatalogSeriesReq struct {
	SeriesId   uint64 `path:"seriesId" validate:"gte=1"`
	Name       string `json:"name" validate:"required,max=128"`
	BrandId    uint64 `json:"brandId" validate:"gte=1"`
	SortWeight int32  `json:"sortWeight" validate:"gte=0"`
}
