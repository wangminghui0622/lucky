package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type UploadObjectLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewUploadObjectLogic(ctx context.Context, svcCtx *svc.ServiceContext) *UploadObjectLogic {
	return &UploadObjectLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// 上传文件到 OSS（管理后台图片等；返回可公开访问的 URL）
func (l *UploadObjectLogic) UploadObject(in *integration.UploadObjectReq) (*integration.UploadObjectResp, error) {
	// todo: add your logic here and delete this line

	return &integration.UploadObjectResp{}, nil
}
