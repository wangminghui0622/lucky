package logic

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"lucky/apps/base/base"
	gachapb "lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"
	"lucky/apps/trade/trade"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type eligibilityBinding struct {
	Scene         string
	PolicyID      int64
	PolicyVersion int64
}

type storedFact struct {
	Type        string   `json:"type"`
	IntValue    int64    `json:"intValue,omitempty"`
	StringValue string   `json:"stringValue,omitempty"`
	BoolValue   bool     `json:"boolValue,omitempty"`
	StringList  []string `json:"stringList,omitempty"`
}

// normalizeEligibilityFacts 把请求事实规范化为可持久化 JSON，并返回规范化后的快照。
func normalizeEligibilityFacts(in map[string]*trade.EligibilityFact) (map[string]storedFact, string) {
	out := make(map[string]storedFact, len(in))
	for key, fact := range in {
		if fact == nil || fact.Value == nil {
			continue
		}
		switch value := fact.Value.(type) {
		case *trade.EligibilityFact_IntValue:
			out[key] = storedFact{Type: "int", IntValue: value.IntValue}
		case *trade.EligibilityFact_StringValue:
			out[key] = storedFact{Type: "string", StringValue: value.StringValue}
		case *trade.EligibilityFact_BoolValue:
			out[key] = storedFact{Type: "bool", BoolValue: value.BoolValue}
		case *trade.EligibilityFact_StringList:
			fact := storedFact{Type: "stringList"}
			if value.StringList != nil {
				fact.StringList = append([]string(nil), value.StringList.Values...)
			}
			out[key] = fact
		}
	}
	raw, _ := json.Marshal(out)
	if len(out) == 0 {
		return out, "{}"
	}
	return out, string(raw)
}

func factsFromJSON(raw string) map[string]storedFact {
	out := make(map[string]storedFact)
	if strings.TrimSpace(raw) == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

func storedFactsToProto(in map[string]storedFact) map[string]*base.FactValue {
	out := make(map[string]*base.FactValue, len(in))
	for key, fact := range in {
		switch fact.Type {
		case "int":
			out[key] = &base.FactValue{Value: &base.FactValue_IntValue{IntValue: fact.IntValue}}
		case "string":
			out[key] = &base.FactValue{Value: &base.FactValue_StringValue{StringValue: fact.StringValue}}
		case "bool":
			out[key] = &base.FactValue{Value: &base.FactValue_BoolValue{BoolValue: fact.BoolValue}}
		case "stringList":
			out[key] = &base.FactValue{Value: &base.FactValue_StringList{
				StringList: &base.StringList{Values: append([]string(nil), fact.StringList...)},
			}}
		}
	}
	return out
}

func gashaponBindings(pool *gachapb.Pool) []eligibilityBinding {
	if pool == nil {
		return nil
	}
	out := make([]eligibilityBinding, 0, len(pool.EligibilityBindings))
	for _, binding := range pool.EligibilityBindings {
		if binding == nil {
			continue
		}
		out = append(out, eligibilityBinding{
			Scene: binding.Scene, PolicyID: binding.PolicyId, PolicyVersion: binding.PolicyVersion,
		})
	}
	return out
}

func infiniteBindings(pool *infinitepb.Pool) []eligibilityBinding {
	if pool == nil {
		return nil
	}
	out := make([]eligibilityBinding, 0, len(pool.EligibilityBindings))
	for _, binding := range pool.EligibilityBindings {
		if binding == nil {
			continue
		}
		out = append(out, eligibilityBinding{
			Scene: binding.Scene, PolicyID: binding.PolicyId, PolicyVersion: binding.PolicyVersion,
		})
	}
	return out
}

// evaluateDrawEligibility 按 server_v2 的绑定语义评估 DRAW 资格。
// configured=false 表示旧赏池未声明 eligibilityBindings，继续按场景评估已发布策略。
func evaluateDrawEligibility(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, configured bool, bindings []eligibilityBinding, facts map[string]storedFact) error {
	protoFacts := storedFactsToProto(facts)
	if !configured {
		_, err := svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId: order.RequestID, UserId: order.UserID, BoxId: order.PoolID,
			Scene: "DRAW", Facts: protoFacts,
		})
		if err != nil {
			return err
		}
		return nil
	}
	for i, binding := range bindings {
		if strings.ToUpper(strings.TrimSpace(binding.Scene)) != "DRAW" {
			continue
		}
		_, err := svcCtx.Base.EvaluatePolicy(ctx, &base.EvaluatePolicyReq{
			RequestId:     fmt.Sprintf("%s:eligibility:%d", order.RequestID, i),
			UserId:        order.UserID,
			BoxId:         order.PoolID,
			Scene:         "DRAW",
			PolicyId:      binding.PolicyID,
			PolicyVersion: binding.PolicyVersion,
			Facts:         protoFacts,
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func isPolicyRejected(err error) bool {
	if err == nil {
		return false
	}
	code := status.Code(err)
	return isDefinite(err) || code == codes.Aborted
}
