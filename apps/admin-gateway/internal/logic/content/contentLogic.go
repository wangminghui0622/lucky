package content

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	marketingpb "lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type Logic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func New(ctx context.Context, svcCtx *svc.ServiceContext) *Logic {
	return &Logic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func pageParams(page, size int) (uint32, uint32) {
	if page <= 0 {
		page = 1
	}
	if size <= 0 {
		size = 15
	}
	if size > 100 {
		size = 100
	}
	return uint32(page), uint32(size)
}

func (l *Logic) ListActivities(req *types.ActivityListReq) (*types.ActivityListResp, error) {
	page, size := pageParams(req.Page, req.PageSize)
	reply, err := l.svcCtx.MarketingRpc.ListActivities(l.ctx, &marketingpb.ListActivitiesRequest{
		Page: page, PageSize: size, Keyword: req.Keyword,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ActivityListResp{Total: reply.Total, Items: make([]types.Activity, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, activityToType(item))
	}
	return out, nil
}

func (l *Logic) GetActivity(id uint64) (*types.Activity, error) {
	item, err := l.svcCtx.MarketingRpc.GetActivity(l.ctx, &marketingpb.GetActivityRequest{Id: id})
	if err != nil {
		return nil, err
	}
	out := activityToType(item)
	return &out, nil
}

func (l *Logic) UpsertActivity(req *types.ActivityUpsertReq) (*types.Activity, error) {
	item, err := l.svcCtx.MarketingRpc.UpsertActivity(l.ctx, &marketingpb.UpsertActivityRequest{
		Activity: &marketingpb.Activity{
			Id: req.Id, ActivityKey: req.ActivityKey, Name: req.Name, Description: req.Description,
			Protocol: req.Protocol, Enabled: req.Enabled, StartAtUnixMillis: req.StartAtUnixMillis,
			EndAtUnixMillis: req.EndAtUnixMillis, DailyStart: req.DailyStart, DailyEnd: req.DailyEnd,
			Images: req.Images, ImageMap: req.ImageMap, Params: req.Params,
		},
	})
	if err != nil {
		return nil, err
	}
	out := activityToType(item)
	return &out, nil
}

func (l *Logic) ListAnnouncements(req *types.ContentListReq) (*types.AnnouncementListResp, error) {
	page, size := pageParams(req.Page, req.PageSize)
	reply, err := l.svcCtx.MarketingRpc.ListAnnouncements(l.ctx, &marketingpb.ListAnnouncementsRequest{Page: page, PageSize: size})
	if err != nil {
		return nil, err
	}
	out := &types.AnnouncementListResp{Total: reply.Total, Items: make([]types.Announcement, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, announcementToType(item))
	}
	return out, nil
}

func (l *Logic) GetAnnouncement(id uint64) (*types.Announcement, error) {
	item, err := l.svcCtx.MarketingRpc.GetAnnouncement(l.ctx, &marketingpb.GetAnnouncementRequest{Id: id})
	if err != nil {
		return nil, err
	}
	out := announcementToType(item)
	return &out, nil
}

func (l *Logic) UpsertAnnouncement(req *types.AnnouncementUpsertReq) (*types.Announcement, error) {
	item, err := l.svcCtx.MarketingRpc.UpsertAnnouncement(l.ctx, &marketingpb.UpsertAnnouncementRequest{
		Announcement: &marketingpb.Announcement{
			Id: req.Id, Title: req.Title, Type: req.Type, PublishAtUnixMillis: req.PublishAtUnixMillis,
			Visible: req.Visible, JumpType: req.JumpType, JumpTarget: req.JumpTarget, Content: req.Content,
		},
	})
	if err != nil {
		return nil, err
	}
	out := announcementToType(item)
	return &out, nil
}

func (l *Logic) ListBanners(req *types.ContentListReq) (*types.BannerListResp, error) {
	page, size := pageParams(req.Page, req.PageSize)
	reply, err := l.svcCtx.MarketingRpc.ListBanners(l.ctx, &marketingpb.ListBannersRequest{Page: page, PageSize: size})
	if err != nil {
		return nil, err
	}
	out := &types.BannerListResp{Total: reply.Total, Items: make([]types.Banner, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, bannerToType(item))
	}
	return out, nil
}

func (l *Logic) GetBanner(id uint64) (*types.Banner, error) {
	item, err := l.svcCtx.MarketingRpc.GetBanner(l.ctx, &marketingpb.GetBannerRequest{Id: id})
	if err != nil {
		return nil, err
	}
	out := bannerToType(item)
	return &out, nil
}

func (l *Logic) UpsertBanner(req *types.BannerUpsertReq) (*types.Banner, error) {
	item, err := l.svcCtx.MarketingRpc.UpsertBanner(l.ctx, &marketingpb.UpsertBannerRequest{
		Banner: &marketingpb.Banner{
			Id: req.Id, Position: req.Position, Type: req.Type, Name: req.Name, ImageUrl: req.ImageUrl,
			Visible: req.Visible, TargetPoolId: req.TargetPoolId, PopupType: req.PopupType,
			PopupTargetType: req.PopupTargetType, PopupTargetId: req.PopupTargetId, PopupContent: req.PopupContent,
		},
	})
	if err != nil {
		return nil, err
	}
	out := bannerToType(item)
	return &out, nil
}

func (l *Logic) ListPopups(req *types.ContentListReq) (*types.PopupListResp, error) {
	page, size := pageParams(req.Page, req.PageSize)
	reply, err := l.svcCtx.MarketingRpc.ListPopups(l.ctx, &marketingpb.ListPopupsRequest{Page: page, PageSize: size})
	if err != nil {
		return nil, err
	}
	out := &types.PopupListResp{Total: reply.Total, Items: make([]types.Popup, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, popupToType(item))
	}
	return out, nil
}

func (l *Logic) GetPopup(id uint64) (*types.Popup, error) {
	item, err := l.svcCtx.MarketingRpc.GetPopup(l.ctx, &marketingpb.GetPopupRequest{Id: id})
	if err != nil {
		return nil, err
	}
	out := popupToType(item)
	return &out, nil
}

func (l *Logic) UpsertPopup(req *types.PopupUpsertReq) (*types.Popup, error) {
	item, err := l.svcCtx.MarketingRpc.UpsertPopup(l.ctx, &marketingpb.UpsertPopupRequest{
		Popup: &marketingpb.Popup{
			Id: req.Id, ActiveDisplay: req.ActiveDisplay, Status: req.Status, SortOrder: req.SortOrder,
			Name: req.Name, Type: req.Type, Condition: req.Condition, JumpType: req.JumpType,
			JumpTarget: req.JumpTarget, ImageUrl: req.ImageUrl, Content: req.Content,
		},
	})
	if err != nil {
		return nil, err
	}
	out := popupToType(item)
	return &out, nil
}

func activityToType(item *marketingpb.Activity) types.Activity {
	if item == nil {
		return types.Activity{}
	}
	images := item.Images
	if images == nil {
		images = []string{}
	}
	imageMap := item.ImageMap
	if imageMap == nil {
		imageMap = map[string]string{}
	}
	params := item.Params
	if params == nil {
		params = map[string]string{}
	}
	return types.Activity{
		Id: item.Id, ActivityKey: item.ActivityKey, Name: item.Name, Description: item.Description,
		Protocol: item.Protocol, Enabled: item.Enabled, StartAtUnixMillis: item.StartAtUnixMillis,
		EndAtUnixMillis: item.EndAtUnixMillis, DailyStart: item.DailyStart, DailyEnd: item.DailyEnd,
		Images: images, ImageMap: imageMap, Params: params,
		CreatedAtUnixMillis: item.CreatedAtUnixMillis, UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
	}
}

func announcementToType(item *marketingpb.Announcement) types.Announcement {
	if item == nil {
		return types.Announcement{}
	}
	return types.Announcement{
		Id: item.Id, Title: item.Title, Type: item.Type, PublishAtUnixMillis: item.PublishAtUnixMillis,
		Visible: item.Visible, JumpType: item.JumpType, JumpTarget: item.JumpTarget, Content: item.Content,
		CreatedAtUnixMillis: item.CreatedAtUnixMillis, UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
	}
}

func bannerToType(item *marketingpb.Banner) types.Banner {
	if item == nil {
		return types.Banner{}
	}
	return types.Banner{
		Id: item.Id, Position: item.Position, Type: item.Type, Name: item.Name, ImageUrl: item.ImageUrl,
		Visible: item.Visible, TargetPoolId: item.TargetPoolId, PopupType: item.PopupType,
		PopupTargetType: item.PopupTargetType, PopupTargetId: item.PopupTargetId, PopupContent: item.PopupContent,
		CreatedAtUnixMillis: item.CreatedAtUnixMillis, UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
	}
}

func popupToType(item *marketingpb.Popup) types.Popup {
	if item == nil {
		return types.Popup{}
	}
	return types.Popup{
		Id: item.Id, ActiveDisplay: item.ActiveDisplay, Status: item.Status, SortOrder: item.SortOrder,
		Name: item.Name, Type: item.Type, Condition: item.Condition, JumpType: item.JumpType,
		JumpTarget: item.JumpTarget, ImageUrl: item.ImageUrl, Content: item.Content,
		CreatedAtUnixMillis: item.CreatedAtUnixMillis, UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
	}
}
