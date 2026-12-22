package content

import (
	"lucky/apps/admin-gateway/internal/types"
	marketingpb "lucky/apps/marketing/marketing"
)

func homeEntryToType(item *marketingpb.HomeEntry) types.HomeEntry {
	if item == nil {
		return types.HomeEntry{}
	}
	return types.HomeEntry{
		Id: item.Id, Key: item.Key, Name: item.Name, Icon: item.Icon, IconUrl: item.IconUrl,
		Background: item.Background, Action: item.Action, Path: item.Path, Sort: item.Sort,
		Visible: item.Visible, CreatedAtUnixMillis: item.CreatedAtUnixMillis,
		UpdatedAtUnixMillis: item.UpdatedAtUnixMillis,
	}
}

func (l *Logic) ListHomeEntries() (*types.HomeEntryListResp, error) {
	reply, err := l.svcCtx.MarketingRpc.ListHomeEntries(l.ctx, &marketingpb.ListHomeEntriesRequest{})
	if err != nil {
		return nil, err
	}
	out := &types.HomeEntryListResp{Total: reply.Total, Items: make([]types.HomeEntry, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, homeEntryToType(item))
	}
	return out, nil
}

func (l *Logic) SaveHomeEntries(req *types.SaveHomeEntriesReq) (*types.HomeEntryListResp, error) {
	items := make([]*marketingpb.HomeEntry, 0, len(req.Items))
	for _, item := range req.Items {
		visible := true
		if item.Visible != nil {
			visible = *item.Visible
		}
		items = append(items, &marketingpb.HomeEntry{
			Key: item.Key, Name: item.Name, Icon: item.Icon, IconUrl: item.IconUrl,
			Background: item.Background, Action: item.Action, Path: item.Path, Sort: item.Sort,
			Visible: visible,
		})
	}
	reply, err := l.svcCtx.MarketingRpc.UpsertHomeEntries(l.ctx, &marketingpb.UpsertHomeEntriesRequest{Items: items})
	if err != nil {
		return nil, err
	}
	out := &types.HomeEntryListResp{Total: reply.Total, Items: make([]types.HomeEntry, 0, len(reply.Items))}
	for _, item := range reply.Items {
		out.Items = append(out.Items, homeEntryToType(item))
	}
	return out, nil
}
