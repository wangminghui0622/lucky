package logic

import (
	"context"

	"lucky/apps/base/base"
	"lucky/apps/base/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type CreatePolicyRevisionLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewCreatePolicyRevisionLogic(ctx context.Context, svcCtx *svc.ServiceContext) *CreatePolicyRevisionLogic {
	return &CreatePolicyRevisionLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *CreatePolicyRevisionLogic) CreatePolicyRevision(in *base.CreatePolicyRevisionRequest) (*base.EligibilityPolicyRecord, error) {
	// todo: add your logic here and delete this line

	return &base.EligibilityPolicyRecord{}, nil
}
