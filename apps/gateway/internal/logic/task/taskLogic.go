package task

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"lucky/apps/gateway/internal/svc"
	"lucky/apps/gateway/internal/types"
	"lucky/apps/task/task"
	"lucky/pkg/utils/userctx"

	"github.com/zeromicro/go-zero/core/logx"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"
)

type TaskLogic struct {
	logx.Logger
	ctx    context.Context
	svcCtx *svc.ServiceContext
}

func NewTaskLogic(ctx context.Context, svcCtx *svc.ServiceContext) *TaskLogic {
	return &TaskLogic{Logger: logx.WithContext(ctx), ctx: ctx, svcCtx: svcCtx}
}

func currentUser(ctx context.Context) (int64, error) {
	userID, ok := userctx.FromContext(ctx)
	if !ok || userID <= 0 {
		return 0, status.Error(codes.Unauthenticated, "unauthorized")
	}
	return userID, nil
}

func (l *TaskLogic) List(req *types.ListTasksReq) (*types.ListTasksResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TaskRpc.ListTasks(l.ctx, &task.ListTasksReq{
		UserId: userID, Period: task.TaskPeriod(req.Period),
		PageSize: uint32(req.PageSize), PageToken: req.PageToken,
	})
	if err != nil {
		return nil, err
	}
	out := &types.ListTasksResp{
		Tasks:         make([]types.TaskItemResp, 0, len(reply.Tasks)),
		NextPageToken: reply.NextPageToken,
		Passes:        make([]types.PassViewItemResp, 0, len(reply.Passes)),
	}
	for _, view := range reply.Tasks {
		if view.Definition == nil {
			continue
		}
		out.Tasks = append(out.Tasks, types.TaskItemResp{
			TaskId: int64(view.Definition.TaskId), Version: int64(view.Definition.Version),
			Name: view.Definition.Name, Period: int32(view.Definition.Period), Metric: int32(view.Definition.Metric),
			Target: view.Definition.Target, CycleLimit: view.Definition.CycleLimit,
			RewardTemplateId: view.Definition.RewardTemplateId, RewardCount: view.Definition.RewardCount,
			Progress: view.Progress, Claimed: view.Claimed, State: int32(view.State),
		})
	}
	for _, pass := range reply.Passes {
		item := types.PassViewItemResp{
			PassId: pass.PassId, Version: pass.Version, Name: pass.Name,
			XpPerLevel: pass.XpPerLevel, MaxLevel: pass.MaxLevel, XpPerSpendMinor: pass.XpPerSpendMinor,
			PremiumLine: int32(pass.PremiumLine), PremiumMemberLevel: pass.PremiumMemberLevel,
			Xp: pass.Xp, Level: pass.Level, Premium: pass.Premium,
			Rewards: make([]types.PassRewardItemResp, 0, len(pass.Rewards)),
		}
		for _, reward := range pass.Rewards {
			item.Rewards = append(item.Rewards, types.PassRewardItemResp{
				Level: reward.Level, Track: int32(reward.Track),
				RewardTemplateId: reward.RewardTemplateId, RewardCount: reward.RewardCount,
			})
		}
		out.Passes = append(out.Passes, item)
	}
	if reply.Member != nil {
		member := &types.MemberViewResp{
			SpendMinor: reply.Member.SpendMinor, Level: reply.Member.Level,
			Tiers: make([]types.MemberTierItemResp, 0, len(reply.Member.Tiers)),
		}
		for _, tier := range reply.Member.Tiers {
			member.Tiers = append(member.Tiers, types.MemberTierItemResp{
				Level: tier.Level, SpendMinor: tier.SpendMinor,
				RewardTemplateId: tier.RewardTemplateId, RewardCount: tier.RewardCount,
			})
		}
		out.Member = member
	}
	return out, nil
}

func (l *TaskLogic) SignIn(taskID int64, req *types.SignInTaskReq) (*types.SignInTaskResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	reply, err := l.svcCtx.TaskRpc.SignInTask(l.ctx, &task.SignInTaskReq{
		UserId: userID, TaskId: taskID, Version: req.Version,
	})
	if err != nil {
		return nil, err
	}
	return &types.SignInTaskResp{Streak: reply.Streak, CalendarDate: reply.CalendarDate, AlreadySigned: reply.AlreadySigned}, nil
}

func (l *TaskLogic) Claim(taskID int64, req *types.ClaimTaskReq) (*types.ClaimTaskResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(req.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	reply, err := l.svcCtx.TaskRpc.ClaimTask(l.ctx, &task.ClaimTaskReq{
		UserId: userID, TaskId: taskID, Version: req.Version, RequestId: requestID,
	})
	if err != nil {
		return nil, err
	}
	return &types.ClaimTaskResp{
		RewardTemplateId: reply.RewardTemplateId, RewardCount: reply.RewardCount, Claimed: reply.Claimed,
	}, nil
}

func (l *TaskLogic) ClaimPass(passID int64, req *types.ClaimPassRewardReq) (*types.ClaimPassRewardResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(req.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	reply, err := l.svcCtx.TaskRpc.ClaimPassReward(l.ctx, &task.ClaimPassRewardReq{
		UserId: userID, PassId: passID, Level: req.Level, Track: task.PassTrack(req.Track), RequestId: requestID,
	})
	if err != nil {
		return nil, err
	}
	return &types.ClaimPassRewardResp{
		Level: reply.Level, Track: int32(reply.Track),
		RewardTemplateId: reply.RewardTemplateId, RewardCount: reply.RewardCount,
	}, nil
}

func (l *TaskLogic) ClaimMember(req *types.ClaimMemberRewardReq) (*types.ClaimMemberRewardResp, error) {
	userID, err := currentUser(l.ctx)
	if err != nil {
		return nil, err
	}
	requestID := strings.TrimSpace(req.RequestId)
	if requestID == "" {
		requestID = uuid.NewString()
	}
	reply, err := l.svcCtx.TaskRpc.ClaimMemberReward(l.ctx, &task.ClaimMemberRewardReq{
		UserId: userID, Level: req.Level, RequestId: requestID,
	})
	if err != nil {
		return nil, err
	}
	return &types.ClaimMemberRewardResp{
		RewardTemplateId: reply.RewardTemplateId, RewardCount: reply.RewardCount, Claimed: reply.Claimed,
	}, nil
}
