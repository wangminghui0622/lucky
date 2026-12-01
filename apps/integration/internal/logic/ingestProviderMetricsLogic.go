package logic

import (
	"context"

	"lucky/apps/integration/integration"
	"lucky/apps/integration/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type IngestProviderMetricsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewIngestProviderMetricsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *IngestProviderMetricsLogic {
	return &IngestProviderMetricsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *IngestProviderMetricsLogic) IngestProviderMetrics(in *integration.IngestProviderMetricsReq) (*integration.IngestProviderMetricsResp, error) {
	// todo: add your logic here and delete this line

	return &integration.IngestProviderMetricsResp{}, nil
}
