// Code scaffolded by goctl. Safe to edit.
// goctl 1.10.2

package eligibility

import (
	"context"

	"lucky/apps/admin-gateway/internal/svc"
	"lucky/apps/admin-gateway/internal/types"

	"github.com/zeromicro/go-zero/core/logx"
)

type PublishPolicyLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

// 发布条件政策（eligibility.policy:publish；expectedConfigHash CAS）
func NewPublishPolicyLogic(ctx context.Context, svcCtx *svc.ServiceContext) *PublishPolicyLogic {
	return &PublishPolicyLogic{
		Logger: logx.WithContext(ctx),
		ctx:    ctx,
		svcCtx: svcCtx,
	}
}

func (l *PublishPolicyLogic) PublishPolicy(req *types.PublishPolicyReq) (resp *types.EligibilityResp, err error) {
	// todo: add your logic here and delete this line

	return
}
