package identity

import (
	"context"
	"sort"
	"strings"

	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	marketingpb "lucky/apps/marketing/marketing"

	"github.com/zeromicro/go-zero/core/logx"
)

type HomeContentLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewHomeContentLogic(ctx context.Context, svcCtx *svc.ServiceContext) *HomeContentLogic {
	return &HomeContentLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *HomeContentLogic) ListBanners() (*types.HomeBannersResp, error) {
	reply, err := l.svcCtx.MarketingRpc.ListBanners(l.ctx, &marketingpb.ListBannersRequest{Page: 1, PageSize: 100})
	if err != nil {
		return nil, err
	}
	items := make([]types.HomeBannerItem, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil || !item.Visible || strings.TrimSpace(item.ImageUrl) == "" {
			continue
		}
		items = append(items, types.HomeBannerItem{
			Id: item.Id, Position: item.Position, Type: item.Type, Name: item.Name,
			ImageUrl: item.ImageUrl, TargetPoolId: item.TargetPoolId,
		})
	}
	sort.SliceStable(items, func(i, j int) bool {
		if items[i].Position != items[j].Position {
			return items[i].Position < items[j].Position
		}
		return items[i].Id < items[j].Id
	})
	return &types.HomeBannersResp{Items: items, Total: uint64(len(items))}, nil
}

func (l *HomeContentLogic) ListHomeEntries() (*types.HomeEntriesResp, error) {
	reply, err := l.svcCtx.MarketingRpc.ListHomeEntries(l.ctx, &marketingpb.ListHomeEntriesRequest{VisibleOnly: true})
	if err != nil {
		return nil, err
	}
	items := make([]types.HomeQuickEntry, 0, len(reply.Items))
	for _, item := range reply.Items {
		if item == nil || !item.Visible {
			continue
		}
		items = append(items, types.HomeQuickEntry{
			Id: item.Id, Key: item.Key, Name: item.Name, Icon: item.Icon, IconUrl: item.IconUrl,
			Background: item.Background, Action: item.Action, Path: item.Path, Sort: item.Sort,
		})
	}
	return &types.HomeEntriesResp{Items: items, Total: uint64(len(items))}, nil
}
