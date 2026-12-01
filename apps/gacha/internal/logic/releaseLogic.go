package logic

import (
	"context"

	"lucky/apps/gacha/gacha"
	"lucky/apps/gacha/internal/svc"

	"github.com/zeromicro/go-zero/core/logx"
)

type ReleaseLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewReleaseLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ReleaseLogic {
	return &ReleaseLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

func (l *ReleaseLogic) Release(in *gacha.ReleaseRequest) (*gacha.ReleaseResponse, error) {
	released, err := l.svcCtx.Store.Release(l.ctx, in.RequestId, in.Reason)
	if err != nil {
		return nil, mapError(l.ctx, err)
	}
	return &gacha.ReleaseResponse{Released: released}, nil
}
