package types

type PrizeGrade struct {
	Sort     int    `json:"sort"`
	Code     string `json:"code"`
	Category string `json:"category"`
}

type PrizeGradeListResp struct {
	Items []PrizeGrade `json:"items"`
}
