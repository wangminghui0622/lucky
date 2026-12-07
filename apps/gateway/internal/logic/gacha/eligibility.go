package gacha

import (
	"context"

	"lucky/apps/base/base"
	gachapb "lucky/apps/gacha/gacha"
	infinitepb "lucky/apps/gacha/infinite"
	"lucky/apps/gateway/internal/svc"

	"github.com/google/uuid"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type eligibilityCheck struct {
	Scene         string
	PolicyID      int64
	PolicyVersion int64
}

func gachaEligibilityChecks(bindings []*gachapb.EligibilityBinding) []eligibilityCheck {
	out := make([]eligibilityCheck, 0, len(bindings))
	for _, binding := range bindings {
		if binding == nil {
			continue
		}
		out = append(out, eligibilityCheck{Scene: binding.Scene, PolicyID: binding.PolicyId, PolicyVersion: binding.PolicyVersion})
	}
	return out
}

func infiniteEligibilityChecks(bindings []*infinitepb.EligibilityBinding) []eligibilityCheck {
	out := make([]eligibilityCheck, 0, len(bindings))
	for _, binding := range bindings {
		if binding == nil {
			continue
		}
		out = append(out, eligibilityCheck{Scene: binding.Scene, PolicyID: binding.PolicyId, PolicyVersion: binding.PolicyVersion})
	}
	return out
}

// evaluatePoolBindings 返回 (是否允许, 错误)。没有匹配场景绑定时默认允许。
func evaluatePoolBindings(ctx context.Context, svcCtx *svc.ServiceContext, userID, poolID int64, scene string, bindings []eligibilityCheck) (bool, error) {
	for _, binding := range bindings {
		if binding.Scene != scene {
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
