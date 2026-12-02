package eligibility

import (
	"context"
	"encoding/base64"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"
	"lucky/apps/base/base"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type PublishPolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewPublishPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishPolicyLogic {
	return &PublishPolicyLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func (l *PublishPolicyLogic) PublishPolicy(req *types.PublishPolicyReq) (*types.EligibilityPolicyRecord, error) {
	var expected []byte
	if req.ExpectedConfigHash != "" {
		decoded, err := base64.StdEncoding.DecodeString(req.ExpectedConfigHash)
		if err != nil {
			return nil, status.Error(codes.InvalidArgument, "invalid expectedConfigHash")
		}
		expected = decoded
	}
	record, err := l.svcCtx.BaseRpc.PublishPolicy(l.ctx, &base.PublishPolicyRequest{
		TenantId:           eligibilityTenant(l.ctx, 0),
		PolicyId:           uint64(req.PolicyId),
		Version:            uint64(req.Version),
		ExpectedConfigHash: expected,
	})
	if err != nil {
		return nil, err
	}
	out := toPolicyRecord(record)
	return &out, nil
}
