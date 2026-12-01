package types

type ContentListReq struct {
	Page     int `form:"page,default=1"`
	PageSize int `form:"pageSize,default=15"`
}

type ActivityListReq struct {
	Page     int    `form:"page,default=1"`
	PageSize int    `form:"pageSize,default=15"`
	Keyword  string `form:"keyword,optional"`
}

type Activity struct {
	Id                  uint64            `json:"id"`
	ActivityKey         string            `json:"activityKey"`
	Name                string            `json:"name"`
	Description         string            `json:"description"`
	Protocol            string            `json:"protocol"`
	Enabled             bool              `json:"enabled"`
	StartAtUnixMillis   int64             `json:"startAtUnixMillis"`
	EndAtUnixMillis     int64             `json:"endAtUnixMillis"`
	DailyStart          string            `json:"dailyStart"`
	DailyEnd            string            `json:"dailyEnd"`
	Images              []string          `json:"images"`
	ImageMap            map[string]string `json:"imageMap"`
	Params              map[string]string `json:"params"`
	CreatedAtUnixMillis uint64            `json:"createdAtUnixMillis"`
	UpdatedAtUnixMillis uint64            `json:"updatedAtUnixMillis"`
}

type ActivityListResp struct {
	Items []Activity `json:"items"`
	Total uint64     `json:"total"`
}

type ActivityUpsertReq struct {
	Id                uint64            `path:"id,optional"`
	ActivityKey       string            `json:"activityKey"`
	Name              string            `json:"name"`
	Description       string            `json:"description"`
	Protocol          string            `json:"protocol"`
	Enabled           bool              `json:"enabled"`
	StartAtUnixMillis int64             `json:"startAtUnixMillis"`
	EndAtUnixMillis   int64             `json:"endAtUnixMillis"`
	DailyStart        string            `json:"dailyStart"`
	DailyEnd          string            `json:"dailyEnd"`
	Images            []string          `json:"images"`
	ImageMap          map[string]string `json:"imageMap"`
	Params            map[string]string `json:"params"`
}

type Announcement struct {
	Id                  uint64 `json:"id"`
	Title               string `json:"title"`
	Type                int32  `json:"type"`
	PublishAtUnixMillis int64  `json:"publishAtUnixMillis"`
	Visible             bool   `json:"visible"`
	JumpType            string `json:"jumpType"`
	JumpTarget          string `json:"jumpTarget"`
	Content             string `json:"content"`
	CreatedAtUnixMillis uint64 `json:"createdAtUnixMillis"`
	UpdatedAtUnixMillis uint64 `json:"updatedAtUnixMillis"`
}

type AnnouncementListResp struct {
	Items []Announcement `json:"items"`
	Total uint64         `json:"total"`
}

type AnnouncementUpsertReq struct {
	Id                  uint64 `path:"id,optional"`
	Title               string `json:"title"`
	Type                int32  `json:"type"`
	PublishAtUnixMillis int64  `json:"publishAtUnixMillis"`
	Visible             bool   `json:"visible"`
	JumpType            string `json:"jumpType"`
	JumpTarget          string `json:"jumpTarget"`
	Content             string `json:"content"`
}

type Banner struct {
	Id                  uint64 `json:"id"`
	Position            int32  `json:"position"`
	Type                string `json:"type"`
	Name                string `json:"name"`
	ImageUrl            string `json:"imageUrl"`
	Visible             bool   `json:"visible"`
	TargetPoolId        int64  `json:"targetPoolId"`
	PopupType           string `json:"popupType"`
	PopupTargetType     string `json:"popupTargetType"`
	PopupTargetId       string `json:"popupTargetId"`
	PopupContent        string `json:"popupContent"`
	CreatedAtUnixMillis uint64 `json:"createdAtUnixMillis"`
	UpdatedAtUnixMillis uint64 `json:"updatedAtUnixMillis"`
}

type BannerListResp struct {
	Items []Banner `json:"items"`
	Total uint64   `json:"total"`
}

type BannerUpsertReq struct {
	Id              uint64 `path:"id,optional"`
	Position        int32  `json:"position"`
	Type            string `json:"type"`
	Name            string `json:"name"`
	ImageUrl        string `json:"imageUrl"`
	Visible         bool   `json:"visible"`
	TargetPoolId    int64  `json:"targetPoolId"`
	PopupType       string `json:"popupType"`
	PopupTargetType string `json:"popupTargetType"`
	PopupTargetId   string `json:"popupTargetId"`
	PopupContent    string `json:"popupContent"`
}

type Popup struct {
	Id                  uint64 `json:"id"`
	ActiveDisplay       bool   `json:"activeDisplay"`
	Status              string `json:"status"`
	SortOrder           int32  `json:"sortOrder"`
	Name                string `json:"name"`
	Type                string `json:"type"`
	Condition           string `json:"condition"`
	JumpType            string `json:"jumpType"`
	JumpTarget          string `json:"jumpTarget"`
	ImageUrl            string `json:"imageUrl"`
	Content             string `json:"content"`
	CreatedAtUnixMillis uint64 `json:"createdAtUnixMillis"`
	UpdatedAtUnixMillis uint64 `json:"updatedAtUnixMillis"`
}

type PopupListResp struct {
	Items []Popup `json:"items"`
	Total uint64  `json:"total"`
}

type PopupUpsertReq struct {
	Id            uint64 `path:"id,optional"`
	ActiveDisplay bool   `json:"activeDisplay"`
	Status        string `json:"status"`
	SortOrder     int32  `json:"sortOrder"`
	Name          string `json:"name"`
	Type          string `json:"type"`
	Condition     string `json:"condition"`
	JumpType      string `json:"jumpType"`
	JumpTarget    string `json:"jumpTarget"`
	ImageUrl      string `json:"imageUrl"`
	Content       string `json:"content"`
}
