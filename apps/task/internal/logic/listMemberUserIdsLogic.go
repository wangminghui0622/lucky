package logic

import (
	"context"

	"lucky/apps/task/internal/svc"
	"lucky/apps/task/task"

	"github.com/zeromicro/go-zero/core/logx"
)

type ListMemberUserIdsLogic struct {
	ctx    context.Context
	svcCtx *svc.ServiceContext
	logx.Logger
}

func NewListMemberUserIdsLogic(ctx context.Context, svcCtx *svc.ServiceContext) *ListMemberUserIdsLogic {
	return &ListMemberUserIdsLogic{
		ctx:    ctx,
		svcCtx: svcCtx,
		Logger: logx.WithContext(ctx),
	}
}

// ListMemberUserIds 按累计消费区间分页列出会员用户ID（控制台批量发券人群筛选）
func (l *ListMemberUserIdsLogic) ListMemberUserIds(in *task.ListMemberUserIdsReq) (*task.ListMemberUserIdsResp, error) {
	// todo: add your logic here and delete this line

	return &task.ListMemberUserIdsResp{}, nil
}
