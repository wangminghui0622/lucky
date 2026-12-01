package logic

import (
	"context"
	"encoding/json"
	"time"

	"lucky/apps/marketing/internal/store"
	"lucky/apps/marketing/marketing"
	"lucky/pkg/utils/tenantctx"
)

func currentTenant(ctx context.Context) int64 {
	id, err := tenantctx.FromContext(ctx)
	if err != nil || id <= 0 {
		return 1
	}
	return id
}

func millis(t *time.Time) int64 {
	if t == nil {
		return 0
	}
	return t.UnixMilli()
}

func timeFromMillis(ms int64) *time.Time {
	if ms <= 0 {
		return nil
	}
	t := time.UnixMilli(ms)
	return &t
}

func announcementToProto(row *store.AnnouncementRow) *marketing.Announcement {
	if row == nil {
		return nil
	}
	return &marketing.Announcement{
		Id: row.ID, Title: row.Title, Type: row.Type, PublishAtUnixMillis: millis(row.PublishAt),
		Visible: row.Visible != 0, JumpType: row.JumpType, JumpTarget: row.JumpTarget, Content: row.Content,
		CreatedAtUnixMillis: uint64(row.CreatedAt.UnixMilli()), UpdatedAtUnixMillis: uint64(row.UpdatedAt.UnixMilli()),
	}
}

func bannerToProto(row *store.BannerRow) *marketing.Banner {
	if row == nil {
		return nil
	}
	return &marketing.Banner{
		Id: row.ID, Position: row.Position, Type: row.Type, Name: row.Name, ImageUrl: row.ImageURL,
		Visible: row.Visible != 0, TargetPoolId: row.TargetPoolID, PopupType: row.PopupType,
		PopupTargetType: row.PopupTargetType, PopupTargetId: row.PopupTargetID, PopupContent: row.PopupContent,
		CreatedAtUnixMillis: uint64(row.CreatedAt.UnixMilli()), UpdatedAtUnixMillis: uint64(row.UpdatedAt.UnixMilli()),
	}
}

func activityToProto(row *store.ActivityRow) *marketing.Activity {
	if row == nil {
		return nil
	}
	var images []string
	var imageMap map[string]string
	var params map[string]string
	_ = json.Unmarshal([]byte(row.ImagesJSON), &images)
	_ = json.Unmarshal([]byte(row.ImageMapJSON), &imageMap)
	_ = json.Unmarshal([]byte(row.ParamsJSON), &params)
	if images == nil {
		images = []string{}
	}
	if imageMap == nil {
		imageMap = map[string]string{}
	}
	if params == nil {
		params = map[string]string{}
	}
	return &marketing.Activity{
		Id: row.ID, ActivityKey: row.ActivityKey, Name: row.Name, Description: row.Description,
		Protocol: row.Protocol, Enabled: row.Enabled != 0, StartAtUnixMillis: millis(row.StartAt),
		EndAtUnixMillis: millis(row.EndAt), DailyStart: row.DailyStart, DailyEnd: row.DailyEnd,
		Images: images, ImageMap: imageMap, Params: params,
		CreatedAtUnixMillis: uint64(row.CreatedAt.UnixMilli()), UpdatedAtUnixMillis: uint64(row.UpdatedAt.UnixMilli()),
	}
}

func mustJSON(v any) string {
	data, err := json.Marshal(v)
	if err != nil {
		return "null"
	}
	return string(data)
}

func popupToProto(row *store.PopupRow) *marketing.Popup {
	if row == nil {
		return nil
	}
	return &marketing.Popup{
		Id: row.ID, ActiveDisplay: row.ActiveDisplay != 0, Status: row.Status, SortOrder: row.SortOrder,
		Name: row.Name, Type: row.Type, Condition: row.Condition, JumpType: row.JumpType,
		JumpTarget: row.JumpTarget, ImageUrl: row.ImageURL, Content: row.Content,
		CreatedAtUnixMillis: uint64(row.CreatedAt.UnixMilli()), UpdatedAtUnixMillis: uint64(row.UpdatedAt.UnixMilli()),
	}
}
