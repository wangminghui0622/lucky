package campaign

import (
	"encoding/json"
	"strconv"

	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/marketing/marketing"

	"google.golang.org/protobuf/encoding/protojson"
)

func toCampaign(campaign *marketing.Campaign) types.CampaignResp {
	out := types.CampaignResp{
		CampaignKey: campaign.CampaignKey, Kind: campaign.Kind.String(), Name: campaign.Name,
		State: campaign.State.String(), Version: campaign.Version,
		PublishedVersion: campaign.PublishedVersion,
	}
	if campaign.TenantId > 0 {
		out.TenantId = strconv.FormatUint(campaign.TenantId, 10)
	}
	if campaign.CampaignId > 0 {
		out.CampaignId = strconv.FormatUint(campaign.CampaignId, 10)
	}
	if campaign.StartAtUnixMillis > 0 {
		out.StartAtUnixMillis = strconv.FormatInt(campaign.StartAtUnixMillis, 10)
	}
	if campaign.EndAtUnixMillis > 0 {
		out.EndAtUnixMillis = strconv.FormatInt(campaign.EndAtUnixMillis, 10)
	}
	out.Config = json.RawMessage("{}")
	if campaign.Config != nil {
		if raw, err := protojson.Marshal(campaign.Config); err == nil {
			out.Config = raw
		}
	}
	return out
}

func parseCampaignConfig(value map[string]any) *marketing.CampaignConfig {
	if value == nil {
		return &marketing.CampaignConfig{}
	}
	raw, err := json.Marshal(value)
	if err != nil {
		return &marketing.CampaignConfig{}
	}
	config := &marketing.CampaignConfig{}
	if protojson.Unmarshal(raw, config) != nil {
		return &marketing.CampaignConfig{}
	}
	return config
}

func parseMillis(value string) int64 {
	number, _ := strconv.ParseInt(value, 10, 64)
	return number
}
