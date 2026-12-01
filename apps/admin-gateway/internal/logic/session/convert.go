package session

import (
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/ops/ops"
)

func toSessionTokens(in *ops.ConsoleSessionTokens) types.ConsoleSessionTokens {
	if in == nil {
		return types.ConsoleSessionTokens{}
	}
	return types.ConsoleSessionTokens{
		AccessToken: in.AccessToken, RefreshToken: in.RefreshToken, TokenType: in.TokenType,
		AccessExpiresAtUnix: in.AccessExpiresAtUnix, RefreshExpiresAtUnix: in.RefreshExpiresAtUnix,
		SessionId: in.SessionId,
	}
}

func toTotpChallenge(in *ops.ConsoleTotpChallenge) types.ConsoleTotpChallenge {
	if in == nil {
		return types.ConsoleTotpChallenge{}
	}
	return types.ConsoleTotpChallenge{
		LoginTicket: in.LoginTicket, SetupRequired: in.SetupRequired,
		TotpSecret: in.TotpSecret, TotpUri: in.TotpUri,
	}
}

func toGrants(in *ops.ListEffectiveGrantsReply) *types.ListEffectiveGrantsResp {
	out := &types.ListEffectiveGrantsResp{}
	if in == nil {
		return out
	}
	out.PolicyId = in.PolicyId
	out.PolicyVersion = in.PolicyVersion
	out.Grants = make([]types.PermissionGrant, 0, len(in.Grants))
	for _, grant := range in.Grants {
		if grant == nil {
			continue
		}
		out.Grants = append(out.Grants, types.PermissionGrant{
			Resource: grant.Resource, Action: grant.Action, DataScope: int64(grant.DataScope), RuleId: grant.RuleId,
		})
	}
	out.Nodes = make([]types.PermissionNode, 0, len(in.Nodes))
	for _, node := range in.Nodes {
		if node == nil {
			continue
		}
		out.Nodes = append(out.Nodes, types.PermissionNode{
			Resource: node.Resource, Actions: node.Actions, DataScope: int64(node.DataScope),
		})
	}
	return out
}
