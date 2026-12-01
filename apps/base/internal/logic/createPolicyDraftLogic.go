package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePolicyDraftLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePolicyDraftLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePolicyDraftLogic {
	return &CreatePolicyDraftLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ── 控制台：条件政策（版本化+CEL，消息形状 eligibility）──
func (l *CreatePolicyDraftLogic) CreatePolicyDraft(in *base.CreatePolicyDraftRequest) (*base.EligibilityPolicyRecord, error) {
	// todo: add your logic here and delete this line

	return &base.EligibilityPolicyRecord{}, nil
}
