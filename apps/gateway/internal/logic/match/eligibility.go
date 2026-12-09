package match

import (
	"context"
	"strings"

	"lucky/apps/base/base"
	matchpb "lucky/apps/gacha/match"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type eligibilityCheck struct {
	Scene         string
	PolicyID      int64
	PolicyVersion int64
}

func matchEligibilityChecks(bindings []*matchpb.EligibilityBinding) []eligibilityCheck {
	out := make([]eligibilityCheck, 0, len(bindings))
	for _, binding := range bindings {
		if binding == nil {
			continue
		}
		out = append(out, eligibilityCheck{
			Scene: binding.Scene, PolicyID: binding.PolicyId, PolicyVersion: binding.PolicyVersion,
		})
	}
	return out
}

func matchEligibilityFacts(in map[string]types.EligibilityFact) map[string]*base.FactValue {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]*base.FactValue, len(in))
	for key, fact := range in {
		switch {
		case len(fact.StringList) > 0:
			out[key] = &base.FactValue{Value: &base.FactValue_StringList{
				StringList: &base.StringList{Values: fact.StringList},
			}}
		case fact.StringValue != nil:
			out[key] = &base.FactValue{Value: &base.FactValue_StringValue{StringValue: *fact.StringValue}}
		case fact.BoolValue != nil:
			out[key] = &base.FactValue{Value: &base.FactValue_BoolValue{BoolValue: *fact.BoolValue}}
		case fact.IntValue != nil:
			out[key] = &base.FactValue{Value: &base.FactValue_IntValue{IntValue: *fact.IntValue}}
		}
	}
	if len(out) == 0 {
		return nil
	}
	return out
}

// evaluateMatchBindings 返回 (是否允许, 错误)。没有匹配场景绑定时默认允许。
func evaluateMatchBindings(ctx context.Context, svcCtx *svc.ServiceContext, userID, poolID int64, scene string, bindings []eligibilityCheck, facts map[string]*base.FactValue) (bool, error) {
	for _, binding := range bindings {
		if strings.ToUpper(strings.TrimSpace(binding.Scene)) != scene {
			continue
		}
		if userID <= 0 {
			return false, nil
		}
		_, err := svcCtx.BaseRpc.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId:     uuid.NewString(),
			UserId:        userID,
			BoxId:         poolID,
			Scene:         scene,
			PolicyId:      binding.PolicyID,
			PolicyVersion: binding.PolicyVersion,
			Facts:         facts,
		})
		if err != nil {
			if status.Code(err) == codes.Aborted {
				return false, nil
			}
			return false, err
		}
		return true, nil
	}
	return true, nil
}
