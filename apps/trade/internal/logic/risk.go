package logic

import (
	"context"
	"encoding/json"
	"strings"

	"lucky/apps/base/base"
	"lucky/apps/trade/internal/store"
	"lucky/apps/trade/internal/svc"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type storedRiskInput struct {
	DeviceID        int64             `json:"deviceId,omitempty"`
	NumericFeatures map[string]int64  `json:"numericFeatures,omitempty"`
	Context         map[string]string `json:"context,omitempty"`
}

func normalizeRiskInput(deviceID int64, numeric map[string]int64, context map[string]string) (storedRiskInput, string) {
	out := storedRiskInput{DeviceID: deviceID}
	if len(numeric) > 0 {
		out.NumericFeatures = make(map[string]int64, len(numeric))
		for key, value := range numeric {
			key = strings.ToLower(strings.TrimSpace(key))
			if key != "" {
				out.NumericFeatures[key] = value
			}
		}
	}
	if len(context) > 0 {
		out.Context = make(map[string]string, len(context))
		for key, value := range context {
			key = strings.ToLower(strings.TrimSpace(key))
			if key != "" {
				out.Context[key] = value
			}
		}
	}
	raw, _ := json.Marshal(out)
	return out, string(raw)
}

func riskInputFromJSON(raw string) storedRiskInput {
	var out storedRiskInput
	if strings.TrimSpace(raw) == "" {
		return out
	}
	_ = json.Unmarshal([]byte(raw), &out)
	return out
}

// evaluateDrawRisk 调用风控并只放行 allow/observe；其余动作返回 Aborted 供订单置失败。
func evaluateDrawRisk(ctx context.Context, svcCtx *svc.ServiceContext, order *store.Order, amountFen int64) error {
	input := riskInputFromJSON(order.RiskInputJSON)
	resp, err := svcCtx.Base.RiskEvaluate(ctx, &base.RiskEvaluateReq{
		RequestId:       order.RequestID,
		UserId:          order.UserID,
		BoxId:           order.PoolID,
		Scene:           "DRAW",
		AmountFen:       amountFen,
		DeviceId:        input.DeviceID,
		NumericFeatures: input.NumericFeatures,
		Context:         input.Context,
	})
	if err != nil {
		return err
	}
	if resp == nil {
		return status.Error(codes.Internal, "risk decision is empty")
	}
	if resp.Action == base.RiskDecisionAction_RISK_DECISION_ACTION_ALLOW ||
		resp.Action == base.RiskDecisionAction_RISK_DECISION_ACTION_OBSERVE {
		return nil
	}
	reason := resp.Reason
	if reason == "" {
		reason = "RISK_" + resp.Action.String()
	}
	return status.Error(codes.Aborted, reason)
}
